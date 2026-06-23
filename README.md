# linker-ffmpeg-go

一个基于FFmpeg的Go语言封装库，提供简单易用的视频处理API，支持音频提取、视频分段和关键帧提取等功能。

## 功能特性

- **音频提取**：从视频文件中提取音频流
- **视频分段**：将视频文件分割为指定时长的小段
- **关键帧提取**：按时间间隔提取视频关键帧
- **视频时长获取**：获取视频文件的总时长
- **跨平台支持**：内置多种平台的FFmpeg二进制文件
- **进度回调**：实时获取处理进度

## 安装方法

```bash
go get -u github.com/mackjosn/linker-ffmpeg-go/pkg/ffmpeg
```

## 快速开始

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"

	ffmpeg "github.com/mackjosn/linker-ffmpeg-go/pkg/ffmpeg"
)

func main() {
	// 创建FFmpeg实例，设置进度回调
	ffmpegInstance, err := ffmpeg.NewFFmpeg(func(progress *ffmpeg.Progress) {
		fmt.Printf("Progress: %.2f%%\n", progress.Percentage)
	})
	if err != nil {
		panic(err)
	}

	// 使用示例：视频分段
	segmentParams := &ffmpeg.SplitVideoParams{
		InputPath:    "input.mp4",
		OutputDir:    "/tmp/segments",
		SegmentTime:  10, // 每10秒一个分段
		OutputPrefix: "segment_",
	}

	segments, err := ffmpegInstance.SplitVideo(segmentParams)
	if err != nil {
		fmt.Printf("Failed to split video: %v\n", err)
		return
	}

	fmt.Printf("Split video into %d segments\n", len(segments))
}
```

## API参考

### 主要类型

- `FFmpeg`：FFmpeg工具实例
- `Progress`：进度信息结构体
- `ExtractAudioParams`：音频提取参数
- `SplitVideoParams`：视频分段参数
- `ExtractKeyFramesParams`：关键帧提取参数
- `TranscodeParams`：视频转码参数 ⭐新增
- `CoverParams`：封面生成参数 ⭐新增
- `ClipParams`：视频剪辑参数 ⭐新增
- `MergeAudioParams`：音频合并参数 ⭐新增
- `ConcatVideosParams`：视频拼接参数 ⭐新增

### 主要方法

#### 创建实例
- `NewFFmpeg(callback ProgressCallback) (*FFmpeg, error)`：创建FFmpeg实例，使用默认临时目录
- `NewFFmpegWithExtractPath(extractPath string, callback ProgressCallback) (*FFmpeg, error)`：使用指定释放路径创建实例
- `NewFFmpegWithPath(ffmpegPath string, callback ProgressCallback) (*FFmpeg, error)`：使用指定FFmpeg路径创建实例

#### 基础功能
- `ExtractAudio(params *ExtractAudioParams) error`：提取音频流
- `SplitVideo(params *SplitVideoParams) ([]string, error)`：视频分段
- `ExtractKeyFrames(params *ExtractKeyFramesParams) ([]string, error)`：提取关键帧
- `GetVideoDuration(inputPath string) (int64, error)`：获取视频时长

#### 高级功能 ⭐新增
- `Transcode(params *TranscodeParams) error`：视频转码(支持宽高、码率、CRF等参数)
- `GenerateCover(params *CoverParams) error`：生成视频封面(指定时间点截图)
- `Clip(params *ClipParams) error`：视频剪辑(指定起止时间)
- `MergeAudio(params *MergeAudioParams) error`：合并多个音频文件
- `ConcatVideos(params *ConcatVideosParams) error`：拼接多个视频文件

#### Context支持 ⭐新增
所有高级功能都提供WithContext版本,支持超时和取消:
- `TranscodeWithContext(ctx context.Context, params *TranscodeParams) error`
- `GenerateCoverWithContext(ctx context.Context, params *CoverParams) error`
- `ClipWithContext(ctx context.Context, params *ClipParams) error`
- `MergeAudioWithContext(ctx context.Context, params *MergeAudioParams) error`
- `ConcatVideosWithContext(ctx context.Context, params *ConcatVideosParams) error`

## 示例代码

### 1. 音频提取

```go
params := &ffmpeg.ExtractAudioParams{
	InputPath:  "input.mp4",
	OutputPath: "output.mp3",
}

err := ffmpegInstance.ExtractAudio(params)
if err != nil {
	fmt.Printf("Failed to extract audio: %v\n", err)
}
```

### 2. 视频分段

```go
params := &ffmpeg.SplitVideoParams{
	InputPath:    "input.mp4",
	OutputDir:    "/tmp/segments",
	SegmentTime:  10, // 每10秒一个分段
	OutputPrefix: "segment_",
}

segments, err := ffmpegInstance.SplitVideo(params)
if err != nil {
	fmt.Printf("Failed to split video: %v\n", err)
}
```

### 3. 关键帧提取

```go
params := &ffmpeg.ExtractKeyFramesParams{
	InputPath:     "input.mp4",
	OutputDir:     "/tmp/keyframes",
	FrameInterval: 5, // 每5秒提取一个关键帧
	OutputPrefix:  "keyframe_",
}

keyframes, err := ffmpegInstance.ExtractKeyFrames(params)
if err != nil {
	fmt.Printf("Failed to extract keyframes: %v\n", err)
}
```

### 4. 视频转码 ⭐新增

```go
params := &ffmpeg.TranscodeParams{
	Input:    "input.avi",
	Output:   "output.mp4",
	Width:    1280,
	Height:   720,
	BitRate:  2000,    // 2000kbps
	CRF:      23,      // 质量参数
	FPS:      30,      // 帧率
	Threads:  4,       // 线程数
}

err := ffmpegInstance.Transcode(params)
if err != nil {
	fmt.Printf("Failed to transcode: %v\n", err)
}

// 带超时的转码
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
defer cancel()

err = ffmpegInstance.TranscodeWithContext(ctx, params)
```

### 5. 生成封面 ⭐新增

```go
params := &ffmpeg.CoverParams{
	Input:    "video.mp4",
	Output:   "cover.jpg",
	Position: 5.0,   // 第5秒
	Quality:  2,     // 图片质量(1-31,越小越好)
}

err := ffmpegInstance.GenerateCover(params)
if err != nil {
	fmt.Printf("Failed to generate cover: %v\n", err)
}
```

### 6. 视频剪辑 ⭐新增

```go
params := &ffmpeg.ClipParams{
	Input:     "video.mp4",
	Output:    "clip.mp4",
	StartTime: 10.0,  // 从第10秒开始
	EndTime:   30.0,  // 到第30秒结束
}

err := ffmpegInstance.Clip(params)
if err != nil {
	fmt.Printf("Failed to clip video: %v\n", err)
}
```

### 7. 音频合并 ⭐新增

```go
params := &ffmpeg.MergeAudioParams{
	Inputs: []string{"audio1.mp3", "audio2.mp3", "audio3.mp3"},
	Output: "merged.mp3",
}

err := ffmpegInstance.MergeAudio(params)
if err != nil {
	fmt.Printf("Failed to merge audio: %v\n", err)
}
```

### 8. 视频拼接 ⭐新增

```go
params := &ffmpeg.ConcatVideosParams{
	Inputs: []string{"video1.mp4", "video2.mp4", "video3.mp4"},
	Output: "concatenated.mp4",
}

err := ffmpegInstance.ConcatVideos(params)
if err != nil {
	fmt.Printf("Failed to concat videos: %v\n", err)
}
```

## 注意事项

1. 首次使用时，库会自动提取FFmpeg二进制文件到指定目录或临时目录
2. 处理大文件时，建议设置适当的进度回调，以便监控处理进度
3. 确保输入文件路径正确，并且有足够的权限访问和写入输出目录
4. 不同平台的FFmpeg二进制文件已内置，无需额外安装
5. **高级功能支持context超时控制**，建议使用WithContext版本避免长时间阻塞
6. **视频剪辑使用copy模式**（不重新编码），速度极快但要求输出格式兼容

## 许可证

MIT License
