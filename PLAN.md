# linker-ffmpeg-go 功能完善计划

> 分支: `feature/complete-ffmpeg` | 日期: 2026-06-23

## 目标

将 linker-ffmpeg-go 从基础 FFmpeg 封装库，升级为覆盖流媒体处理全场景的 Go 库。遵循 `interface → Go实现` 模式，确保未来可无缝切换 Rust 实现。

## 当前状态

已实现 9 个功能：`ExtractAudio` / `SplitVideo` / `ExtractKeyFrames` / `GetVideoDuration` / `Transcode` / `GenerateCover` / `Clip` / `MergeAudio` / `ConcatVideos`

## 架构约定

- 所有功能通过 `ffmpeg.Service` 接口暴露
- 实现类为 `*FFmpeg`，调用方式 `exec.Command`
- FFmpeg/FFprobe 编译期嵌入（gzip），零外部依赖
- 每个方法支持 `context.Context` 取消
- 进度回调通过 stderr 解析

---

## P0：必做（阻断业务闭环）

### 1. Probe — 完整媒体信息探测

**上层需求**: media-processor-go 的 Transcode/Clip 需要知道源文件编码格式、分辨率才能决定转码参数

**FFmpeg 命令**: `ffprobe -v quiet -print_format json -show_format -show_streams <input>`

**返回结构**:
```go
type MediaInfo struct {
    Format   string        `json:"format_name"`   // mp4, mkv, mov ...
    Duration float64       `json:"duration"`      // 秒
    BitRate  int64         `json:"bit_rate"`      // bps
    Size     int64         `json:"size"`          // bytes
    Streams  []StreamInfo  `json:"streams"`
}

type StreamInfo struct {
    Index     int    `json:"index"`
    CodecType string `json:"codec_type"`  // video / audio / subtitle
    CodecName string `json:"codec_name"`  // h264, aac ...
    Width     int    `json:"width"`
    Height    int    `json:"height"`
    FrameRate string `json:"r_frame_rate"`
    Channels  int    `json:"channels"`
    SampleRate int   `json:"sample_rate"` // Hz
}
```

### 2. Remux — 换容器（不重编码）

**上层需求**: mp4→ts、mkv→mp4、mov→mp4 等高频率容器转换

**FFmpeg 命令**:
```bash
ffmpeg -i input.mp4 -c copy -map 0 output.ts
```

**接口**:
```go
Remux(ctx context.Context, input, output string) error
RemuxWithOptions(ctx context.Context, input, output string, opts RemuxOptions) error

type RemuxOptions struct {
    MapAll    bool     // -map 0 (default true)
    VideoCodec string  // -c:v (default "copy")
    AudioCodec string  // -c:a (default "copy")
}
```

### 3. HLS — 切片打包

**上层需求**: 点播分发核心协议，需要输出 .m3u8 + .ts 切片

**FFmpeg 命令**:
```bash
ffmpeg -i input.mp4 \
  -c copy \
  -hls_time 10 \
  -hls_list_size 0 \
  -hls_segment_filename output_%03d.ts \
  output.m3u8
```

**接口**:
```go
type HLSOptions struct {
    SegmentDuration  int      // 切片时长（秒），默认 10
    ListSize         int      // m3u8 条目数，0=全部，默认 0
    OutputDir        string   // 输出目录
    OutputName       string   // 输出文件名（不含扩展名）
    Codec            string   // 编码，"copy"=不重编码
    VideoBitRate     string   // 视频码率
    AudioBitRate     string   // 音频码率
    Resolution       string   // wxh
}

type HLSPackage struct {
    M3U8Path     string   // m3u8 文件路径
    Segments     []string // ts 切片路径列表
    TotalSegments int
}

HLS(ctx context.Context, input string, opts HLSOptions) (*HLSPackage, error)
```

---

## P1：业务对齐（media-processor-go 已设计 API）

### 4. AddWatermark — 水印

**场景**: 文字水印 + 图片水印

```bash
# 文字水印
ffmpeg -i input.mp4 -vf "drawtext=text='Hello':x=10:y=10:fontsize=24:fontcolor=white@0.5" output.mp4

# 图片水印
ffmpeg -i input.mp4 -i watermark.png -filter_complex "overlay=10:10" output.mp4
```

```go
type WatermarkType int
const (
    WatermarkText  WatermarkType = iota
    WatermarkImage
)

type WatermarkOptions struct {
    Type      WatermarkType
    Text      string        // 文字内容
    ImagePath string        // 图片路径
    Position  string        // 位置: "top-left", "top-right", "bottom-left", "bottom-right", "center"
    X, Y      int           // 精确坐标
    FontSize  int
    FontColor string        // "white@0.5"
    Opacity   float64
}
```

### 5. DetectSilence — 静音检测

**场景**: media-processor-go 的 `/audio/silent/interception` 端点

```bash
ffmpeg -i input.mp3 -af silencedetect=noise=-50dB:d=2.0 -f null -
```

```go
type SilenceOptions struct {
    NoiseThreshold float64  // dB, 默认 -50
    MinDuration    float64  // 秒, 默认 2.0
}

type SilenceSegment struct {
    Start    float64
    End      float64
    Duration float64
}
```

### 6. GenerateGIF — 视频转 GIF

**场景**: 社交分享、表情包

```bash
ffmpeg -i input.mp4 -ss 5 -t 3 -vf "fps=10,scale=320:-1:flags=lanczos" output.gif
```

```go
type GIFOptions struct {
    Start   float64  // 开始时间（秒）
    Duration float64 // 时长（秒）
    Width   int      // 输出宽度
    FPS     int      // 帧率，默认 10
    Quality int      // 1-100
}
```

### 7. ChangeSpeed — 变速

**场景**: 短视频创作，快放/慢放

```bash
# 2倍速
ffmpeg -i input.mp4 -filter_complex "[0:v]setpts=0.5*PTS[v];[0:a]atempo=2.0[a]" -map "[v]" -map "[a]" output.mp4
```

```go
ChangeSpeed(ctx context.Context, input, output string, speed float64) error
// speed: 0.5=半速, 1.0=原速, 2.0=倍速
```

### 8. AddSubtitle — 字幕烧录

**场景**: 内容生产，硬字幕

```bash
ffmpeg -i input.mp4 -vf "subtitles=sub.srt" output.mp4
```

```go
type SubtitleOptions struct {
    SubtitlePath string  // srt/ass 文件路径
    FontSize     int
    FontColor    string
}
```

---

## P2：提升竞争力

### 9. AudioNormalize — 响度归一化

```bash
ffmpeg -i input.mp3 -af loudnorm=I=-16:LRA=11:TP=-1.5 output.mp3
```

### 10. AudioWaveform — 波形图生成

```bash
ffmpeg -i input.mp3 -filter_complex "showwavespic=s=640x120" output.png
```

### 11. FilterChain — 通用滤镜链

```go
type FilterChain struct {
    Steps []FilterStep
}
type FilterStep struct {
    Name string
    Args map[string]string
}
Filter(ctx context.Context, input, output string, chain FilterChain) error
```

### 12. Crop / Rotate — 基础编辑

```bash
# 裁剪
ffmpeg -i input.mp4 -vf "crop=w:h:x:y" output.mp4

# 旋转
ffmpeg -i input.mp4 -vf "transpose=1" output.mp4  # 1=顺时针90°
```

---

## P3：远期扩展

| 功能 | 说明 | 命令 |
|------|------|------|
| MultiBitrate | 一次输入多码率输出 | 多次 `-c:v` + `-b:v` |
| DASH | 切片 + mpd 清单 | `-f dash` |
| RTMP Push | 直播推流 | 输出地址改为 `rtmp://...` |
| RemoveAudio | 去音频 | `-an` |

---

## Service 接口总览

```go
type Service interface {
    // 现有（收口）
    ExtractAudio(ctx, input, output string) error
    SplitVideo(ctx, input, outputDir string, segmentSec int) ([]string, error)
    ExtractKeyFrames(ctx, input, outputDir string, intervalSec int) ([]string, error)
    GetVideoDuration(ctx, input string) (int64, error)
    Transcode(ctx, input, output string, opts TranscodeOptions) error
    GenerateCover(ctx, input, output string, position float64) error
    Clip(ctx, input, output string, start, end float64) error
    MergeAudio(ctx, inputs []string, output string) error
    ConcatVideos(ctx, inputs []string, output string) error

    // P0
    Probe(ctx, input string) (*MediaInfo, error)
    Remux(ctx, input, output string) error
    RemuxWithOptions(ctx, input, output string, opts RemuxOptions) error
    HLS(ctx, input string, opts HLSOptions) (*HLSPackage, error)

    // P1
    AddWatermark(ctx, input, output string, opts WatermarkOptions) error
    DetectSilence(ctx, input string, opts SilenceOptions) ([]SilenceSegment, error)
    GenerateGIF(ctx, input, output string, opts GIFOptions) error
    ChangeSpeed(ctx, input, output string, speed float64) error
    AddSubtitle(ctx, input, output string, opts SubtitleOptions) error

    // P2
    AudioNormalize(ctx, input, output string, opts NormalizeOptions) error
    AudioWaveform(ctx, input, output string, opts WaveformOptions) error
    Filter(ctx, input, output string, chain FilterChain) error
    Crop(ctx, input, output string, x, y, w, h int) error
    Rotate(ctx, input, output string, direction int) error
}
```

## 实施顺序

```
1. [Probe]    ← 依赖最少，先做
2. [Remux]    ← 独立功能
3. [HLS]      ← 依赖 Remux 的部分逻辑
   ─── P0 完成，media-processor-go 可对接 ───
4. [Watermark]
5. [DetectSilence]
6. [GenerateGIF]
7. [ChangeSpeed]
8. [AddSubtitle]
   ─── P1 完成 ───
9. [Crop → Rotate → FilterChain]  ← 滤镜组
10. [AudioNormalize]
11. [AudioWaveform]
   ─── P2 完成 ───
12. [MultiBitrate / DASH / RTMP]   ← 按需
```
