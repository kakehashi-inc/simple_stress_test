package worker

import (
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"simple_stress_test/modules/config"
	"simple_stress_test/modules/httpclient"
	"simple_stress_test/modules/logger"
	"simple_stress_test/modules/progress"
	"simple_stress_test/modules/utils"
)

func Run(threadID int, config *config.Config, logDir, cacheDir, cookiesDir string, progress *progress.Progress) error {
	mainLogger := logger.New(filepath.Join(logDir, fmt.Sprintf("thread_%d.log", threadID)), true)
	traceLogger := logger.New(filepath.Join(logDir, fmt.Sprintf("thread_%d_trace.log", threadID)), config.Logging.EnableTrace)
	defer mainLogger.Close()
	defer traceLogger.Close()

	logHelper := logger.NewLogHelper(mainLogger, traceLogger)

	var dirs []string
	var threadCacheDir, threadCookiesDir string

	if config.Cache.Enabled {
		threadCacheDir = filepath.Join(cacheDir, fmt.Sprintf("thread_%d", threadID))
		dirs = append(dirs, threadCacheDir)
	}

	if config.Cookies.Enabled {
		threadCookiesDir = filepath.Join(cookiesDir, fmt.Sprintf("thread_%d", threadID))
		dirs = append(dirs, threadCookiesDir)
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %v", dir, err)
		}
	}

	var client *http.Client
	if config.Cookies.Enabled {
		jar := httpclient.NewCookieJar(threadCookiesDir)
		client = httpclient.NewClient()
		client.Jar = jar
	} else {
		client = httpclient.NewClient()
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(threadID)))

	// ウェイト時間計算用のヘルパー関数を追加
	calculateWaitTime := func(baseWait, fluctuation int) time.Duration {
		if baseWait == 0 {
			return 0
		}

		if fluctuation == 0 {
			return time.Duration(baseWait) * time.Millisecond
		}

		// 基準値±揺らぎの範囲でランダムな値を生成
		waitTime := baseWait + rng.Intn(fluctuation*2+1) - fluctuation

		// 最小値を1msに制限（設定値が0でない場合）
		if waitTime < 1 {
			waitTime = 1
		}

		return time.Duration(waitTime) * time.Millisecond
	}

	for i := 0; i < config.Execution.RepeatCount; i++ {
		if i > 0 {
			if config.Cache.Enabled && config.Cache.ClearInterval > 0 && i%config.Cache.ClearInterval == 0 {
				if err := utils.RecreateDir(threadCacheDir); err != nil {
					return fmt.Errorf("failed to recreate cache directory: %v", err)
				}
				logHelper.Printf("Cache cleared at iteration %d", i+1)
				traceLogger.Printf("Cache directory %s cleared", threadCacheDir)
			}
			if config.Cookies.Enabled && config.Cookies.ClearInterval > 0 && i%config.Cookies.ClearInterval == 0 {
				if err := utils.RecreateDir(threadCookiesDir); err != nil {
					return fmt.Errorf("failed to recreate cookies directory: %v", err)
				}
				jar := httpclient.NewCookieJar(threadCookiesDir)
				client.Jar = jar
				logHelper.Printf("Cookies cleared at iteration %d", i+1)
				traceLogger.Printf("Cookies directory %s cleared", threadCookiesDir)
			}
		}

		urls := make([]string, len(config.URLs))
		copy(urls, config.URLs)
		if config.Execution.Order == "random" {
			utils.ShuffleStrings(urls, rng)
		}

		for j, url := range urls {
			if err := httpclient.ProcessURL(url, client, logHelper.Printf, traceLogger, threadCacheDir); err != nil {
				return err
			}
			progress.Increment()

			if j < len(urls)-1 {
				waitTime := calculateWaitTime(
					config.Execution.Wait.BetweenURLs,
					config.Execution.Wait.BetweenURLsFluctuation,
				)
				if waitTime > 0 {
					mainLogger.Printf("Waiting %dms before processing", waitTime.Milliseconds())
					traceLogger.Printf("Waiting %dms before processing", waitTime.Milliseconds())
					time.Sleep(waitTime)
				}
			}
		}

		logHelper.Printf("Iteration %d completed", i+1)

		if i < config.Execution.RepeatCount-1 {
			waitTime := calculateWaitTime(
				config.Execution.Wait.BetweenIterations,
				config.Execution.Wait.BetweenIterationsFluctuation,
			)
			if waitTime > 0 {
				mainLogger.Printf("Waiting %dms before starting next iteration", waitTime.Milliseconds())
				traceLogger.Printf("Waiting %dms before starting next iteration", waitTime.Milliseconds())
				time.Sleep(waitTime)
			}
		}
	}
	return nil
}
