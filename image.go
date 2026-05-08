package go_image

import (
	"github.com/YUJIAJING0408/go-image/backend/stbi"
	"github.com/YUJIAJING0408/go-image/format"
)

/*
@Date:
@Auth: YUJIAJING
@Desp:
*/

func init() {
	// 注册所有后端
	format.RegisterDecoder(&stbi.Decoder{})
}
