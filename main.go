// Command switch-host-go：跨平台 Hosts 管理工具入口。
// 启动顺序：日志初始化 → 提权检测 → 单实例锁 → 加载配置/数据 → 启动 Fyne。
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"runtime/debug"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"switch-host-go/internal/backup"
	"switch-host-go/internal/elevate"
	"switch-host-go/internal/hosts"
	"switch-host-go/internal/lock"
	"switch-host-go/internal/logx"
	"switch-host-go/internal/store"
	"switch-host-go/internal/ui"
)

func main() {
	if err := run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "switch-host-go: %v\n", err)
		os.Exit(1)
	}
}

func run(argv []string) error {
	// 1) 日志初始化：写入文件以便调试。
	logFile, err := os.OpenFile("switch-host-go.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	defer logFile.Close()
	handler := slog.NewJSONHandler(logFile, &slog.HandlerOptions{Level: slog.LevelDebug})
	logger := slog.New(handler)
	slog.SetDefault(logger)
	ctx := logx.WithLogger(context.Background(), logger)
	logx.L(ctx).Info("startup", "args", len(argv))

	defer func() {
		if r := recover(); r != nil {
			logx.L(ctx).Error("PANIC RECOVERED", slog.Any("panic", r), slog.String("stack", string(debug.Stack())))
		}
	}()

	// 2) 提权：非管理员则重启为管理员后退出当前进程（设计 §4.2）。
	ok, err := elevate.EnsureElevated(ctx, argv)
	if err != nil {
		logx.L(ctx).Error("elevate failed", logx.ErrAttr(err))
		// 提权失败不致命：允许以非管理员继续（写入会在 UI 提示失败）。
	} else if !ok {
		logx.L(ctx).Info("relaunched elevated, exiting current process")
		return nil // 已派生提权进程，当前进程退出。
	}

	// 3) 数据目录 + 单实例锁（设计 §6.4）。
	dir, err := store.DataDir()
	if err != nil {
		return fmt.Errorf("resolve data dir: %w", err)
	}
	if err := store.EnsureDir(dir); err != nil {
		return err
	}
	lk, err := lock.Acquire(ctx, dir)
	if err != nil {
		return fmt.Errorf("另一个实例正在运行: %w", err)
	}
	defer lk.Release()

	// 4) 加载配置与数据。
	st, err := store.NewStore(dir)
	if err != nil {
		return err
	}
	logx.L(ctx).Info("MAIN: Loading config...")
	cfg, err := st.LoadConfig(ctx)
	if err != nil {
		return err
	}
	logx.L(ctx).Info("MAIN: Config loaded successfully")
	hostPath := cfg.HostsPath
	if hostPath == "" {
		hostPath = hosts.DefaultHostsPath()
	}

	// 4.5) 实例化备份管理器并绑定到写入器。
	bm, err := backup.NewManager(dir)
	if err != nil {
		return fmt.Errorf("init backup manager: %w", err)
	}
	writer := hosts.NewWriter(hostPath)
	writer.SetBackup(bm, cfg.AutoBackup, cfg.MaxBackups)

	// 5) 启动 Fyne 并应用自定义现代主题。
	logx.L(ctx).Info("MAIN: Creating Fyne App...")
	a := app.NewWithID("com.switch-host-go")
	logx.L(ctx).Info("MAIN: Fyne App created, setting theme...")
	a.Settings().SetTheme(ui.ModernTheme{})
	logx.L(ctx).Info("MAIN: Theme set, creating window...")
	win := a.NewWindow("switch-host-go")
	logx.L(ctx).Info("MAIN: Window created")

	mw, content, err := ui.NewMainWindow(ctx, win, st, writer, cfg.MarkerPrefix)
	if err != nil {
		return err
	}
	win.SetContent(content)

	tray := ui.NewTray(a, win, func() {
		if err := mw.ApplyHosts(ctx, cfg.MarkerPrefix); err != nil {
			logx.L(ctx).Error("apply hosts failed", logx.ErrAttr(err))
			fyne.CurrentApp().SendNotification(fyne.NewNotification("switch-host-go", "应用失败: "+err.Error()))
		}
	})
	_ = tray
	win.SetCloseIntercept(func() {
		mw.ForceSave()
		a.Quit()
	})

	win.Resize(fyne.NewSize(float32(cfg.Window.Width), float32(cfg.Window.Height)))
	win.ShowAndRun()
	return nil
}
