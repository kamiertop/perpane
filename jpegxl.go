package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"time"
)

// Fedora's system wallpapers can use JPEG XL. Feed only the JXL coder through
// stdin so a filename is never interpreted as an ImageMagick expression.
func decodeJXL(f *os.File, preview bool) (image.Image, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	args := []string{"-limit", "width", "16384", "-limit", "height", "16384", "-limit", "memory", "384MiB", "-limit", "disk", "512MiB", "jxl:-[0]"}
	if preview {
		args = append(args, "-thumbnail", "720x720>")
	}
	cmd := exec.CommandContext(ctx, "magick", append(args, "png24:-")...)
	cmd.Stdin = f
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, fmt.Errorf("读取 JPEG XL 需要 ImageMagick：%w", err)
	}
	img, err := decodePNG(out)
	if err != nil {
		cancel()
	}
	waitErr := cmd.Wait()
	if err != nil {
		return nil, err
	}
	return img, waitErr
}

func decodePNG(stream io.Reader) (image.Image, error) {
	input := bufio.NewReader(stream)
	header, err := input.Peek(33)
	if err != nil {
		return nil, fmt.Errorf("无法解码 JPEG XL 壁纸：%w", err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(header))
	if err != nil {
		return nil, err
	}
	if cfg.Height <= 0 || cfg.Width > 80_000_000/cfg.Height {
		return nil, fmt.Errorf("图片尺寸超出限制（8000 万像素）")
	}
	return png.Decode(input)
}
