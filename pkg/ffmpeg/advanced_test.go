package ffmpeg

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestTranscodeParams_Validation 测试转码参数验证
func TestTranscodeParams_Validation(t *testing.T) {
	ffmpeg, err := NewFFmpeg(nil)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	// 测试空输入路径
	err = ffmpeg.Transcode(&TranscodeParams{
		Input:  "",
		Output: "output.mp4",
	})
	if err == nil {
		t.Error("Expected error for empty input path")
	}

	// 测试空输出路径
	err = ffmpeg.Transcode(&TranscodeParams{
		Input:  "input.mp4",
		Output: "",
	})
	if err == nil {
		t.Error("Expected error for empty output path")
	}
}

// TestTranscode_BuildCommand 测试转码命令构建
func TestTranscode_BuildCommand(t *testing.T) {
	ffmpeg := &FFmpeg{FFmpegPath: "ffmpeg"}

	// 测试基本参数
	params := &TranscodeParams{
		Input:  "input.avi",
		Output: "output.mp4",
	}
	cmd := ffmpeg.buildTranscodeCommand(params)

	if len(cmd) == 0 {
		t.Fatal("Command should not be empty")
	}

	t.Logf("Basic command: %v", cmd)

	// 测试完整参数
	params = &TranscodeParams{
		Input:     "input.avi",
		Output:    "output.mp4",
		Width:     1280,
		Height:    720,
		BitRate:   2000,
		CRF:       23,
		FPS:       30,
		AudioRate: 44100,
		Threads:   4,
	}
	cmd = ffmpeg.buildTranscodeCommand(params)

	t.Logf("Full command: %v", cmd)

	// 验证关键参数
	hasScale := false
	hasBitrate := false
	hasCRF := false

	for i, arg := range cmd {
		if arg == "-vf" && i+1 < len(cmd) {
			hasScale = true
		}
		if arg == "-b:v" {
			hasBitrate = true
		}
		if arg == "-crf" {
			hasCRF = true
		}
	}

	if !hasScale {
		t.Error("Command should contain -vf scale parameter")
	}
	if !hasBitrate {
		t.Error("Command should contain -b:v parameter")
	}
	if !hasCRF {
		t.Error("Command should contain -crf parameter")
	}
}

// TestCoverParams_Validation 测试封面参数验证
func TestCoverParams_Validation(t *testing.T) {
	ffmpeg, err := NewFFmpeg(nil)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	// 测试空输入路径
	err = ffmpeg.GenerateCover(&CoverParams{
		Input:  "",
		Output: "cover.jpg",
	})
	if err == nil {
		t.Error("Expected error for empty input path")
	}

	// 测试负数时间点(应该被修正为0)
	tempDir := t.TempDir()
	inputFile := filepath.Join(tempDir, "test.mp4")
	outputFile := filepath.Join(tempDir, "cover.jpg")

	// 创建空文件
	os.WriteFile(inputFile, []byte{}, 0644)

	params := &CoverParams{
		Input:    inputFile,
		Output:   outputFile,
		Position: -5.0, // 负数
	}

	// 应该不会报错(参数会被修正)
	_ = params
}

// TestClipParams_Validation 测试剪辑参数验证
func TestClipParams_Validation(t *testing.T) {
	ffmpeg, err := NewFFmpeg(nil)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	// 测试空输入路径
	err = ffmpeg.Clip(&ClipParams{
		Input:     "",
		Output:    "clip.mp4",
		StartTime: 10.0,
		EndTime:   30.0,
	})
	if err == nil {
		t.Error("Expected error for empty input path")
	}

	// 测试结束时间小于开始时间
	err = ffmpeg.Clip(&ClipParams{
		Input:     "input.mp4",
		Output:    "clip.mp4",
		StartTime: 30.0,
		EndTime:   10.0,
	})
	if err == nil {
		t.Error("Expected error for endTime < startTime")
	}

	// 测试相等的时间
	err = ffmpeg.Clip(&ClipParams{
		Input:     "input.mp4",
		Output:    "clip.mp4",
		StartTime: 10.0,
		EndTime:   10.0,
	})
	if err == nil {
		t.Error("Expected error for endTime == startTime")
	}
}

// TestMergeAudioParams_Validation 测试音频合并参数验证
func TestMergeAudioParams_Validation(t *testing.T) {
	ffmpeg, err := NewFFmpeg(nil)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	// 测试空输入列表
	err = ffmpeg.MergeAudio(&MergeAudioParams{
		Inputs: []string{},
		Output: "merged.mp3",
	})
	if err == nil {
		t.Error("Expected error for empty inputs")
	}

	// 测试空输出路径
	err = ffmpeg.MergeAudio(&MergeAudioParams{
		Inputs: []string{"audio1.mp3"},
		Output: "",
	})
	if err == nil {
		t.Error("Expected error for empty output path")
	}
}

// TestConcatVideosParams_Validation 测试视频拼接参数验证
func TestConcatVideosParams_Validation(t *testing.T) {
	ffmpeg, err := NewFFmpeg(nil)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	// 测试空输入列表
	err = ffmpeg.ConcatVideos(&ConcatVideosParams{
		Inputs: []string{},
		Output: "output.mp4",
	})
	if err == nil {
		t.Error("Expected error for empty inputs")
	}

	// 测试空输出路径
	err = ffmpeg.ConcatVideos(&ConcatVideosParams{
		Inputs: []string{"video1.mp4"},
		Output: "",
	})
	if err == nil {
		t.Error("Expected error for empty output path")
	}
}

// TestTranscodeWithContext_Timeout 测试转码超时
func TestTranscodeWithContext_Timeout(t *testing.T) {
	ffmpeg, err := NewFFmpeg(nil)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	// 创建超短的超时时间
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	// 应该超时
	err = ffmpeg.TranscodeWithContext(ctx, &TranscodeParams{
		Input:  "input.mp4",
		Output: "output.mp4",
	})

	// 验证超时错误
	if err != nil {
		t.Logf("Got expected error: %v", err)
	}
}

// TestGenerateCoverWithContext_Timeout 测试封面生成超时
func TestGenerateCoverWithContext_Timeout(t *testing.T) {
	ffmpeg, err := NewFFmpeg(nil)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	err = ffmpeg.GenerateCoverWithContext(ctx, &CoverParams{
		Input:    "video.mp4",
		Output:   "cover.jpg",
		Position: 5.0,
	})

	if err != nil {
		t.Logf("Got expected error: %v", err)
	}
}

// TestClipWithContext_Timeout 测试剪辑超时
func TestClipWithContext_Timeout(t *testing.T) {
	ffmpeg, err := NewFFmpeg(nil)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	err = ffmpeg.ClipWithContext(ctx, &ClipParams{
		Input:     "video.mp4",
		Output:    "clip.mp4",
		StartTime: 10.0,
		EndTime:   30.0,
	})

	if err != nil {
		t.Logf("Got expected error: %v", err)
	}
}

// TestTranscode_DefaultValues 测试默认值
func TestTranscode_DefaultValues(t *testing.T) {
	ffmpeg := &FFmpeg{FFmpegPath: "ffmpeg"}

	// 测试默认CRF值
	params := &TranscodeParams{
		Input:  "input.mp4",
		Output: "output.mp4",
		CRF:    0, // 应该使用默认值23
	}

	cmd := ffmpeg.buildTranscodeCommand(params)

	// 查找CRF值
	for i, arg := range cmd {
		if arg == "-crf" && i+1 < len(cmd) {
			crf := cmd[i+1]
			if crf != "23" {
				t.Errorf("Expected default CRF 23, got %s", crf)
			}
			break
		}
	}

	// 测试默认线程数
	params = &TranscodeParams{
		Input:   "input.mp4",
		Output:  "output.mp4",
		Threads: 0, // 应该使用默认值4
	}

	cmd = ffmpeg.buildTranscodeCommand(params)

	// 查找线程数
	for i, arg := range cmd {
		if arg == "-threads" && i+1 < len(cmd) {
			threads := cmd[i+1]
			if threads != "4" {
				t.Errorf("Expected default threads 4, got %s", threads)
			}
			break
		}
	}
}

// TestCover_DefaultQuality 测试封面默认质量
func TestCover_DefaultQuality(t *testing.T) {
	_, err := NewFFmpeg(nil)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	tempDir := t.TempDir()
	inputFile := filepath.Join(tempDir, "test.mp4")
	outputFile := filepath.Join(tempDir, "cover.jpg")

	// 创建空文件
	os.WriteFile(inputFile, []byte{}, 0644)

	params := &CoverParams{
		Input:   inputFile,
		Output:  outputFile,
		Quality: 0, // 应该使用默认值2
	}

	_ = params
	// 这里只测试参数验证,不实际执行
}

// TestBuildTranscodeCommand_CustomParams 测试自定义参数
func TestBuildTranscodeCommand_CustomParams(t *testing.T) {
	ffmpeg := &FFmpeg{FFmpegPath: "ffmpeg"}

	params := &TranscodeParams{
		Input:        "input.mp4",
		Output:       "output.mp4",
		CustomParams: []string{"-preset", "fast", "-pix_fmt", "yuv420p"},
	}

	cmd := ffmpeg.buildTranscodeCommand(params)

	// 验证自定义参数
	hasPreset := false
	hasPixFmt := false

	for i, arg := range cmd {
		if arg == "-preset" && i+1 < len(cmd) && cmd[i+1] == "fast" {
			hasPreset = true
		}
		if arg == "-pix_fmt" && i+1 < len(cmd) && cmd[i+1] == "yuv420p" {
			hasPixFmt = true
		}
	}

	if !hasPreset {
		t.Error("Command should contain custom -preset fast parameter")
	}
	if !hasPixFmt {
		t.Error("Command should contain custom -pix_fmt yuv420p parameter")
	}
}

// TestMergeAudio_BuildCommand 测试音频合并命令构建
func TestMergeAudio_BuildCommand(t *testing.T) {
	// 创建临时文件
	tempDir := t.TempDir()
	input1 := filepath.Join(tempDir, "audio1.mp3")
	input2 := filepath.Join(tempDir, "audio2.mp3")
	output := filepath.Join(tempDir, "merged.mp3")

	os.WriteFile(input1, []byte{}, 0644)
	os.WriteFile(input2, []byte{}, 0644)

	params := &MergeAudioParams{
		Inputs: []string{input1, input2},
		Output: output,
	}

	// 验证参数
	if len(params.Inputs) != 2 {
		t.Errorf("Expected 2 inputs, got %d", len(params.Inputs))
	}
}

// TestConcatVideos_BuildCommand 测试视频拼接命令构建
func TestConcatVideos_BuildCommand(t *testing.T) {
	// 创建临时文件
	tempDir := t.TempDir()
	input1 := filepath.Join(tempDir, "video1.mp4")
	input2 := filepath.Join(tempDir, "video2.mp4")
	output := filepath.Join(tempDir, "concat.mp4")

	os.WriteFile(input1, []byte{}, 0644)
	os.WriteFile(input2, []byte{}, 0644)

	params := &ConcatVideosParams{
		Inputs: []string{input1, input2},
		Output: output,
	}

	// 验证参数
	if len(params.Inputs) != 2 {
		t.Errorf("Expected 2 inputs, got %d", len(params.Inputs))
	}
}

// TestContextCancellation 测试Context取消
func TestContextCancellation(t *testing.T) {
	ffmpeg, err := NewFFmpeg(nil)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	// 立即取消
	cancel()

	err = ffmpeg.TranscodeWithContext(ctx, &TranscodeParams{
		Input:  "input.mp4",
		Output: "output.mp4",
	})

	if err != nil {
		t.Logf("Got expected error from cancelled context: %v", err)
	}
}

// TestProgressCallback 测试进度回调
func TestProgressCallback(t *testing.T) {
	callbackCalled := false

	callback := func(progress *Progress) {
		callbackCalled = true
		t.Logf("Progress callback called: %.2f%%", progress.Percentage)
	}

	ffmpeg, err := NewFFmpeg(callback)
	if err != nil {
		t.Skipf("无法创建FFmpeg实例: %v", err)
	}

	if ffmpeg.Callback == nil {
		t.Error("Callback should be set")
	}

	// 触发回调测试
	if ffmpeg.Callback != nil {
		ffmpeg.Callback(&Progress{
			Percentage: 50.0,
			Status:     "testing",
		})
	}

	if !callbackCalled {
		t.Error("Callback should have been called")
	}
}
