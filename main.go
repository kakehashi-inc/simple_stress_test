package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/urfave/cli/v2"

	"simple_stress_test/modules/config"
	"simple_stress_test/modules/progress"
	"simple_stress_test/modules/utils"
	"simple_stress_test/modules/worker"
)

func main() {
	app := &cli.App{
		Name:  "simple_stress_test",
		Usage: "A simple stress testing tool for web applications",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to config file (default: simple_stress_test.yaml in executable directory)",
			},
		},
		Action: func(c *cli.Context) error {
			// 実行ファイルのディレクトリを取得
			execDir, err := config.GetExecutableDir()
			if err != nil {
				return fmt.Errorf("failed to get executable directory: %v", err)
			}

			// 設定ファイルのパスを決定
			configPath := c.String("config")
			if configPath == "" {
				configPath = filepath.Join(execDir, "simple_stress_test.yaml")
			} else if !filepath.IsAbs(configPath) {
				// 相対パスの場合は現在のディレクトリからの相対パスとして解釈
				currentDir, err := os.Getwd()
				if err != nil {
					return fmt.Errorf("failed to get current directory: %v", err)
				}
				configPath = filepath.Join(currentDir, configPath)
			}

			// 設定ファイルの読み込み
			conf, err := config.Load(configPath)
			if err != nil {
				return fmt.Errorf("failed to load config: %v", err)
			}

			// Display test initialization summary
			fmt.Println("=== Simple Stress Test Initialization ===")
			fmt.Printf("Number of target URLs: %d\n", len(conf.URLs))
			fmt.Printf("Concurrent executions: %d\n", conf.Execution.ParallelCount)
			fmt.Printf("Repeat count: %d\n", conf.Execution.RepeatCount)
			fmt.Printf("Total requests: %d\n", len(conf.URLs)*conf.Execution.ParallelCount*conf.Execution.RepeatCount)
			fmt.Println("=====================================")

			// ログディレクトリの作成
			timestamp := time.Now().Format("2006-01-02_15-04-05")
			logDir := filepath.Join(execDir, "logs", timestamp)
			if err := os.MkdirAll(logDir, 0755); err != nil {
				return fmt.Errorf("failed to create log directory: %v", err)
			}

			var cacheDir, cookiesDir string

			// キャッシュディレクトリの設定（有効な場合のみ）
			if conf.Cache.Enabled {
				cacheDir = filepath.Join(execDir, "cache")
				if conf.Cache.CleanupOnStart {
					if err := utils.CleanDirContents(cacheDir); err != nil {
						return fmt.Errorf("failed to clean cache directory contents: %v", err)
					}
				} else {
					// ディレクトリが存在しない場合のみ作成
					if err := os.MkdirAll(cacheDir, 0755); err != nil {
						return fmt.Errorf("failed to create cache directory: %v", err)
					}
				}
				if conf.Cache.CleanupOnExit {
					defer func() {
						if conf.Cache.Enabled {
							if err := utils.CleanDirContents(cacheDir); err != nil {
								log.Printf("failed to clean cache directory contents: %v", err)
							}
						}
					}()
				}
			}

			// クッキーディレクトリの設定（有効な場合のみ）
			if conf.Cookies.Enabled {
				cookiesDir = filepath.Join(execDir, "cookies")
				if conf.Cookies.CleanupOnStart {
					if err := utils.CleanDirContents(cookiesDir); err != nil {
						return fmt.Errorf("failed to clean cookies directory contents: %v", err)
					}
				} else {
					// ディレクトリが存在しない場合のみ作成
					if err := os.MkdirAll(cookiesDir, 0755); err != nil {
						return fmt.Errorf("failed to create cookies directory: %v", err)
					}
				}
				if conf.Cookies.CleanupOnExit {
					defer func() {
						if conf.Cookies.Enabled {
							if err := utils.CleanDirContents(cookiesDir); err != nil {
								log.Printf("failed to clean cookies directory contents: %v", err)
							}
						}
					}()
				}
			}

			// 開始の表示
			fmt.Print("\nStarting stress test\n\n")

			// 進捗バーの作成
			prog := progress.New(conf.Execution.ParallelCount * conf.Execution.RepeatCount * len(conf.URLs))

			// 初期プログレス表示
			prog.Display()

			// エラーチャネルの作成
			errChan := make(chan error, conf.Execution.ParallelCount)

			var wg sync.WaitGroup
			for i := 0; i < conf.Execution.ParallelCount; i++ {
				wg.Add(1)
				go func(threadID int) {
					defer wg.Done()
					if err := worker.Run(threadID, conf, logDir, cacheDir, cookiesDir, prog); err != nil {
						errChan <- fmt.Errorf("thread %d error: %v", threadID, err)
					}
				}(i)
			}

			// すべてのgoroutineの完了を待つ
			go func() {
				wg.Wait()
				close(errChan)
			}()

			// エラーの監視
			for err := range errChan {
				return fmt.Errorf("critical error occurred: %v", err)
			}

			// 最後の進捗表示を完了表示に更新
			fmt.Printf("\n\n\033[KTest completed!\n")
			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
