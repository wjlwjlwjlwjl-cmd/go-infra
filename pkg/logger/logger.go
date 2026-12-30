package logger

import (
	"log/slog"
	"os"
	"path/filepath"
)

// 给日志加上打印文件名和行号，在 main 函数中调用
import (
    "github.com/lmittmann/tint"
)

func HandleLogger() {
    slog.SetDefault(slog.New(tint.NewHandler(os.Stdout, &tint.Options{
        AddSource: true,
        ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
            if a.Key == slog.SourceKey {
                if src, ok := a.Value.Any().(*slog.Source); ok && src != nil {
                    source := *src
                    source.File = filepath.Base(source.File)
                    return slog.Any(slog.SourceKey, &source)
                }
            }
            return a
        },
    })))
}