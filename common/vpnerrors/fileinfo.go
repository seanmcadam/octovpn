package vpnerrors

import (
	"fmt"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
)

func FileLocationData(depth int) (str string) {
	pc, fp, line, _ := runtime.Caller(depth)
	fn := runtime.FuncForPC(pc).Name()
	_, file := filepath.Split(fp)
	_, funcName := filepath.Split(fn)

	if method, ok := reflect.TypeOf(funcName).MethodByName(funcName); ok {
		str = fmt.Sprintf("%s:%d[%s]%s", file, line, method.Name, funcName)
	} else {
		str = fmt.Sprintf("{%s:%d}[-]%s", file, line, funcName)
	}
	return str
}

func formatError() (str string) {
	// Get Error Funtion, and strip the 'New' from the beginning of it
	pc, _, _, _ := runtime.Caller(1)
	fn := runtime.FuncForPC(pc).Name()
	_, ErrorFuncName := filepath.Split(fn)
	ErrorFuncName = strings.TrimPrefix(ErrorFuncName, "vpnerrors.New")

	return "[" + ErrorFuncName + "] " + FileLocationData(3) + ":"
}
