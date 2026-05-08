package backend

import (
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

var lib uintptr
var (
	stbiLoad                    func(filename string, w, h, comp *int32, reqComp int32) unsafe.Pointer
	stbiLoadFromMemory          func(buffer unsafe.Pointer, len int32, w, h, comp *int32, reqComp int32) unsafe.Pointer
	stbiImageFree               func(data unsafe.Pointer)
	stbiFailureReason           func() string
	stbiSetFlip                 func(flag int32)
	stbiSetFlipVerticallyOnLoad func(flag int32)
	stbiLoadF                   func(filename string, w, h, comp *int32, reqComp int32) unsafe.Pointer // 浮点 =
)

func init() {
	// 加载 DLL
	handle, err := syscall.LoadLibrary("stb_image.dll")
	lib = uintptr(handle)
	if err != nil {
		panic(err)
	}
	// 注册函数，注意参数类型必须与 C 调用约定严格一致
	purego.RegisterLibFunc(&stbiLoad, lib, "stbi_load")
	purego.RegisterLibFunc(&stbiLoadFromMemory, lib, "stbi_load_from_memory")
	purego.RegisterLibFunc(&stbiImageFree, lib, "stbi_image_free")
	purego.RegisterLibFunc(&stbiSetFlip, lib, "stbi_set_flip")
	purego.RegisterLibFunc(&stbiSetFlipVerticallyOnLoad, lib, "stbi_set_flip_vertically_on_load")
	purego.RegisterLibFunc(&stbiFailureReason, lib, "stbi_failure_reason")
	purego.RegisterLibFunc(&stbiLoadF, lib, "stbi_load_f")
}
