package xiaohongshu

import (
	"context"
	"time"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/xiaohongshu-mcp/humanize"
)

const (
	// MaxPageResults keeps browser reads bounded to reduce risk-control and token pressure.
	MaxPageResults = 50

	maxPageScrollRounds = 12
	maxPageIdleRounds   = 3
	pageScrollWait      = 3 * time.Second
	pageScrollPoll      = 300 * time.Millisecond
)

type feedReader func() ([]Feed, error)

// collectLazyLoadedFeeds scrolls the current page and merges feed batches until
// maxResults is reached. The caller owns the initial read and the tab/query
// validation inside read. Scroll failures return the safely collected prefix.
func collectLazyLoadedFeeds(
	ctx context.Context,
	page *rod.Page,
	initial []Feed,
	maxResults int,
	read feedReader,
) ([]Feed, error) {
	if maxResults <= 0 {
		return initial, nil
	}
	if maxResults > MaxPageResults {
		maxResults = MaxPageResults
	}

	collected := make([]Feed, 0, maxResults)
	seen := make(map[string]struct{}, maxResults)
	collected = appendUniqueFeeds(collected, seen, initial, maxResults)

	idleRounds := 0
	for round := 0; round < maxPageScrollRounds && len(collected) < maxResults && idleRounds < maxPageIdleRounds; round++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if _, err := page.Eval(`() => {
			const root = document.scrollingElement || document.documentElement;
			const viewport = Math.max(window.innerHeight || 0, 600);
			const target = Math.max(0, root.scrollHeight - Math.round(viewport * 0.15));
			window.scrollTo({top: target, behavior: "smooth"});
			return target;
		}`); err != nil {
			logrus.Warnf("列表滚动失败，返回已收集的 %d 条笔记: %v", len(collected), err)
			break
		}

		humanize.Delay(ctx, humanize.BetweenScroll)
		added, err := waitForMoreFeeds(ctx, &collected, seen, maxResults, pageScrollWait, read)
		if err != nil {
			return nil, err
		}
		if added {
			idleRounds = 0
		} else {
			idleRounds++
		}
	}

	return collected, nil
}

func appendUniqueFeeds(dst []Feed, seen map[string]struct{}, feeds []Feed, limit int) []Feed {
	for _, feed := range feeds {
		key := feed.ID
		if key == "" {
			key = feed.XsecToken
		}
		if key == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		dst = append(dst, feed)
		if len(dst) >= limit {
			return dst
		}
	}
	return dst
}

func waitForMoreFeeds(
	ctx context.Context,
	collected *[]Feed,
	seen map[string]struct{},
	limit int,
	timeout time.Duration,
	read feedReader,
) (bool, error) {
	before := len(*collected)
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		feeds, err := read()
		if err == nil {
			*collected = appendUniqueFeeds(*collected, seen, feeds, limit)
			if len(*collected) >= limit {
				return true, nil
			}
		}

		timer := time.NewTimer(pageScrollPoll)
		select {
		case <-ctx.Done():
			timer.Stop()
			return false, ctx.Err()
		case <-timer.C:
		}
	}
	return len(*collected) > before, nil
}
