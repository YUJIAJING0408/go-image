# go-image

一个基于 [Purego](https://github.com/ebitengine/purego) 的纯 Go 图像加载与保存库，无 cgo 依赖，支持多种常见格式。当前阶段已完整封装 `stb_image` 读取与 `stb_image_write` 写入，提供统一且可扩展的架构。

## 特性

- 零 cgo 依赖：通过 Purego 直接调用编译好的 C 动态库，跨平台编译更简单，无 CGO 开销。
- 格式全面：支持 JPEG、PNG、BMP、TGA、PSD、GIF、HDR、PIC、PNM 等多种图像格式的读取，以及 PNG、BMP、TGA、JPEG、HDR 的写入。
- 统一抽象：所有图像均转换为统一的 `format.Image`，包含像素数据类型、颜色通道等信息，方便后续处理。
- 可扩展架构：通过 `Decoder` 和 `Encoder` 接口轻松接入新的图像编解码后端。
- 简单易用：顶层 API 仅 `Open` 与 `Save`，自动根据扩展名选择后端。

## 安装

使用 `go get` 安装：

    go get github.com/YUJIAJING0408/go-image

导入路径为 `github.com/YUJIAJING0408/go-image`。

注意：需要将编译好的 `stb_image_full.dll`（Windows）或对应的 `.so` / `.dylib` 放在可执行文件目录或系统库路径中。编译 C 源码请参考项目内的 `csrc/` 目录。

## 快速开始

- 通过 `goimage.Open("image.png")` 打开任意支持的图像，返回 `*format.Image`。
- 使用 `goimage.Save(img, "output.jpg")` 保存图像，格式由扩展名自动选择。
- 也可以直接使用后端模块进行更精细的控制，例如通过 `stbi.Decoder{}` 解码，或构造 `stbi.Encoder` 设置 JPEG 质量、垂直翻转等参数。

详细 API 可查看源码或后续文档。

## 当前支持格式

### 读取

| 格式 | 扩展名 | 说明 |
|------|--------|------|
| JPEG | .jpg, .jpeg | Baseline & progressive, 8-bit, RGB/灰度 |
| PNG  | .png | 1/2/4/8/16-bit, 支持 α 通道 |
| BMP  | .bmp | 1/4/8/16/24/32-bit, 无 RLE 压缩 |
| TGA  | .tga | 8-bit, 包括 RLE 和调色板类型 |
| PSD  | .psd | 合并图层，8/16-bit RGB |
| GIF  | .gif | 静态帧，自动转换为 RGBA |
| HDR  | .hdr | Radiance RGBE, 浮点数据 |
| PIC  | .pic | Softimage PIC |
| PNM  | .ppm, .pgm | 二进制 PPM/PGM |

### 写入

| 格式 | 扩展名 | 说明 |
|------|--------|------|
| PNG  | .png | 8-bit, 支持 RGBA |
| JPEG | .jpg, .jpeg | 8-bit, 可调质量 (1-100) |
| BMP  | .bmp | 8-bit RGB 或 RGBA |
| TGA  | .tga | 8-bit, 可选 RLE 压缩 |
| HDR  | .hdr | 浮点数据 |

## 项目结构
```bash
go-image/
├── backend/                  # 各编解码后端实现
│   └── stbi/                 # stb_image 封装
│       ├── stbi.go           # Purego 绑定与初始化
│       ├── decoder.go        # 实现 Decoder 接口
│       └── encoder.go        # 实现 Encoder 接口
├── csrc/                     # C 源码与编译产物（不参与 Go 编译）
│   └── stb_image/
│       ├── stb_image.h
│       ├── stb_image_write.h
│       └── stb_image_full.dll
├── example                   # 示例
│   ├── 
│   └── 
├── format/                   # 通用图像抽象
│   ├── format.go             # PixelFormat, Image 等核心类型
│   └── registry.go           # Decoder / Encoder 接口及注册机制
├── process                   # 处理器
│   ├── process.go            # 处理器接口定义
│   └── resize.go             # 缩放
├── go.mod
├── image.go                  # 顶层 API (Open, Save)
└── README.md
```
## 未来路线图

- 已完成：
    - `stb_image` 读取与 `stb_image_write` 写入的 Purego 封装
    - 统一图像模型 (`format.Image`) 及注册式后端架构
- 计划中：
    - 图像显示：集成类似 OpenCV `imshow` 的功能
    - 内存编码：支持直接编码到字节切片（利用 `stbi_write_*_to_func`）
    - 更多后端：`libpng` / `libjpeg-turbo` 提供更高性能的编解码，`libwebp` / `libheif` 支持现代格式
    - 图像处理：实现 `process` 包，包含缩放、裁剪、旋转、颜色空间转换等纯 Go 操作
    - 跨平台构建：提供各平台的预编译动态库，简化安装流程

## 贡献

欢迎提交 Issue 和 Pull Request！前往 [GitHub 仓库](https://github.com/YUJIAJING0408/go-image) 参与讨论。

## 许可证
本项目基于 MIT License 开源。所封装的 `stb_image` 和 `stb_image_write` 属于公共领域，其完整许可见头文件。