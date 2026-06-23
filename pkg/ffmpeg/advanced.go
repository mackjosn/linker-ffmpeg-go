package ffmpeg

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// TranscodeParams 视频转码参数
type TranscodeParams struct {
	Input        string   // 输入文件路径
	Output       string   // 输出文件路径
	Width        int      // 目标宽度 (0=保持原样)
	Height       int      // 目标高度 (0=保持原样)
	BitRate      int      // 视频码率 (kbps, 0=自动)
	CRF          int      // 质量参数 (0-51, 默认23)
	FPS          int      // 帧率 (0=保持原样)
	AudioRate    int      // 音频采样率 (0=保持原样)
	Threads      int      // 线程数 (0=自动)
	CustomParams []string // 自定义FFmpeg参数
}

// Transcode 视频转码
func (f *FFmpeg) Transcode(params *TranscodeParams) error {
	return f.TranscodeWithContext(context.Background(), params)
}

// TranscodeWithContext 视频转码(支持context取消)
func (f *FFmpeg) TranscodeWithContext(ctx context.Context, params *TranscodeParams) error {
	if params.Input == "" || params.Output == "" {
		return fmt.Errorf("input and output paths are required")
	}

	// 构建FFmpeg命令
	cmd := f.buildTranscodeCommand(params)

	// 执行命令
	return f.executeCommand(ctx, cmd, nil)
}

// buildTranscodeCommand 构建转码命令
func (f *FFmpeg) buildTranscodeCommand(params *TranscodeParams) []string {
	cmd := []string{
		f.FFmpegPath,
		"-i", params.Input,
	}

	// 视频缩放
	if params.Width > 0 && params.Height > 0 {
		cmd = append(cmd, "-vf", fmt.Sprintf("scale=%d:%d", params.Width, params.Height))
	}

	// 码率
	if params.BitRate > 0 {
		cmd = append(cmd, "-b:v", fmt.Sprintf("%dk", params.BitRate))
	}

	// CRF质量参数
	crf := params.CRF
	if crf == 0 {
		crf = 23
	}
	cmd = append(cmd, "-crf", fmt.Sprintf("%d", crf))

	// 帧率
	if params.FPS > 0 {
		cmd = append(cmd, "-r", fmt.Sprintf("%d", params.FPS))
	}

	// 音频采样率
	if params.AudioRate > 0 {
		cmd = append(cmd, "-ar", fmt.Sprintf("%d", params.AudioRate))
	}

	// 线程数
	threads := params.Threads
	if threads == 0 {
		threads = 4
	}
	cmd = append(cmd, "-threads", fmt.Sprintf("%d", threads))

	// 自定义参数
	if len(params.CustomParams) > 0 {
		cmd = append(cmd, params.CustomParams...)
	}

	// 输出文件
	cmd = append(cmd, "-y", params.Output)

	return cmd
}

// CoverParams 封面生成参数
type CoverParams struct {
	Input    string  // 输入视频路径
	Output   string  // 输出图片路径
	Position float64 // 截取时间点(秒)
	Quality  int     // 图片质量 (1-31, 默认2)
}

// GenerateCover 生成视频封面
func (f *FFmpeg) GenerateCover(params *CoverParams) error {
	return f.GenerateCoverWithContext(context.Background(), params)
}

// GenerateCoverWithContext 生成视频封面(支持context取消)
func (f *FFmpeg) GenerateCoverWithContext(ctx context.Context, params *CoverParams) error {
	if params.Input == "" || params.Output == "" {
		return fmt.Errorf("input and output paths are required")
	}

	position := params.Position
	if position < 0 {
		position = 0
	}

	quality := params.Quality
	if quality == 0 {
		quality = 2
	}

	cmd := []string{
		f.FFmpegPath,
		"-ss", fmt.Sprintf("%.2f", position),
		"-i", params.Input,
		"-vframes", "1",
		"-q:v", fmt.Sprintf("%d", quality),
		"-y", params.Output,
	}

	return f.executeCommand(ctx, cmd, nil)
}

// ClipParams 视频剪辑参数
type ClipParams struct {
	Input     string  // 输入文件路径
	Output    string  // 输出文件路径
	StartTime float64 // 开始时间(秒)
	EndTime   float64 // 结束时间(秒)
}

// Clip 视频剪辑
func (f *FFmpeg) Clip(params *ClipParams) error {
	return f.ClipWithContext(context.Background(), params)
}

// ClipWithContext 视频剪辑(支持context取消)
func (f *FFmpeg) ClipWithContext(ctx context.Context, params *ClipParams) error {
	if params.Input == "" || params.Output == "" {
		return fmt.Errorf("input and output paths are required")
	}

	duration := params.EndTime - params.StartTime
	if duration <= 0 {
		return fmt.Errorf("endTime must be greater than startTime")
	}

	cmd := []string{
		f.FFmpegPath,
		"-ss", fmt.Sprintf("%.2f", params.StartTime),
		"-i", params.Input,
		"-t", fmt.Sprintf("%.2f", duration),
		"-c", "copy",
		"-y", params.Output,
	}

	return f.executeCommand(ctx, cmd, nil)
}

// MergeAudioParams 音频合并参数
type MergeAudioParams struct {
	Inputs []string // 输入音频文件列表
	Output string   // 输出文件路径
}

// MergeAudio 合并多个音频文件
func (f *FFmpeg) MergeAudio(params *MergeAudioParams) error {
	return f.MergeAudioWithContext(context.Background(), params)
}

// MergeAudioWithContext 合并音频(支持context取消)
func (f *FFmpeg) MergeAudioWithContext(ctx context.Context, params *MergeAudioParams) error {
	if len(params.Inputs) == 0 || params.Output == "" {
		return fmt.Errorf("inputs and output paths are required")
	}

	cmd := []string{f.FFmpegPath}

	for _, input := range params.Inputs {
		cmd = append(cmd, "-i", input)
	}

	cmd = append(cmd, "-filter_complex", fmt.Sprintf("concat=n=%d:v=0:a=1", len(params.Inputs)))
	cmd = append(cmd, "-y", params.Output)

	return f.executeCommand(ctx, cmd, nil)
}

// executeCommand 执行FFmpeg命令的通用方法
func (f *FFmpeg) executeCommand(ctx context.Context, cmd []string, progressCallback func(line string)) error {
	if len(cmd) == 0 {
		return fmt.Errorf("command is empty")
	}

	execCtx := ctx
	if execCtx == nil {
		execCtx = context.Background()
	}

	command := exec.CommandContext(execCtx, cmd[0], cmd[1:]...)

	stderr, err := command.StderrPipe()
	if err != nil {
		return fmt.Errorf("获取stderr失败: %w", err)
	}

	if err := command.Start(); err != nil {
		return fmt.Errorf("启动FFmpeg失败: %w", err)
	}

	if progressCallback != nil {
		go func() {
			buf := make([]byte, 1024)
			for {
				n, err := stderr.Read(buf)
				if n > 0 {
					progressCallback(string(buf[:n]))
				}
				if err != nil {
					break
				}
			}
		}()
	}

	err = command.Wait()
	if err != nil {
		return fmt.Errorf("FFmpeg执行失败: %w", err)
	}

	return nil
}

// ConcatVideosParams 视频拼接参数
type ConcatVideosParams struct {
	Inputs []string // 输入视频列表
	Output string   // 输出文件路径
}

// ConcatVideos 拼接多个视频(相同编码格式)
func (f *FFmpeg) ConcatVideos(params *ConcatVideosParams) error {
	return f.ConcatVideosWithContext(context.Background(), params)
}

// ConcatVideosWithContext 视频拼接(支持context)
func (f *FFmpeg) ConcatVideosWithContext(ctx context.Context, params *ConcatVideosParams) error {
	if len(params.Inputs) == 0 || params.Output == "" {
		return fmt.Errorf("inputs and output paths are required")
	}

	tempDir := os.TempDir()
	listFile := filepath.Join(tempDir, fmt.Sprintf("concat_list_%d.txt", time.Now().UnixNano()))

	content := ""
	for _, input := range params.Inputs {
		content += fmt.Sprintf("file '%s'\n", input)
	}

	if err := os.WriteFile(listFile, []byte(content), 0644); err != nil {
		return fmt.Errorf("创建列表文件失败: %w", err)
	}
	defer os.Remove(listFile)

	cmd := []string{
		f.FFmpegPath,
		"-f", "concat",
		"-safe", "0",
		"-i", listFile,
		"-c", "copy",
		"-y", params.Output,
	}

	return f.executeCommand(ctx, cmd, nil)
}
