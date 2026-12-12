package applog

import (
	"fmt"
	cliamp "github.com/cliamp/provider-qobuz/sdk"
)

func log(level, format string, v ...any) {
	_ = cliamp.Call("log", map[string]string{"level": level, "message": fmt.Sprintf(format, v...)}, nil)
}
func Debug(f string, v ...any)     { log("debug", f, v...) }
func Info(f string, v ...any)      { log("info", f, v...) }
func UserWarn(f string, v ...any)  { log("warn", f, v...) }
func UserError(f string, v ...any) { log("error", f, v...) }
