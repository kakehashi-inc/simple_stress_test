package worker

import (
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"simple_stress_test/modules/config"
	customhttp "simple_stress_test/modules/http"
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
		jar := customhttp.NewCookieJar(threadCookiesDir)
		client = &http.Client{Jar: jar}
	} else {
		client = &http.Client{}
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(threadID)))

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
				jar := customhttp.NewCookieJar(threadCookiesDir)
				client.Jar = jar
				logHelper.Printf("Cookies cleared at iteration %d", i+1)
				traceLogger.Printf("Cookies directory %s cleared", threadCookiesDir)
			}
		}

		urls := make([]string, len(config.URLs))
		copy(urls, config.URLs)
		if config.Execution.Order == "random" {
			utils.ShuffleStrings(urls, rng)
			logHelper.Printf("Iteration %d: Processing URLs in random order: %v", i+1, urls)
		} else {
			logHelper.Printf("Iteration %d: Processing URLs in sequential order: %v", i+1, urls)
		}

		for j, url := range urls {
			if err := customhttp.ProcessURL(url, client, logHelper.Printf, traceLogger, threadCacheDir); err != nil {
				return err
			}
			progress.Increment()

			if j < len(urls)-1 && config.Execution.Wait.BetweenURLs > 0 {
				mainLogger.Printf("Waiting %dms before processing", config.Execution.Wait.BetweenURLs)
				traceLogger.Printf("Waiting %dms before processing", config.Execution.Wait.BetweenURLs)
				time.Sleep(time.Duration(config.Execution.Wait.BetweenURLs) * time.Millisecond)
			}
		}

		logHelper.Printf("Iteration %d completed", i+1)

		if i < config.Execution.RepeatCount-1 && config.Execution.Wait.BetweenIterations > 0 {
			mainLogger.Printf("Waiting %dms before starting next iteration", config.Execution.Wait.BetweenIterations)
			traceLogger.Printf("Waiting %dms before starting next iteration", config.Execution.Wait.BetweenIterations)
			time.Sleep(time.Duration(config.Execution.Wait.BetweenIterations) * time.Millisecond)
		}
	}
	return nil
}
