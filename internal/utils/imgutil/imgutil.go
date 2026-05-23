// Package imgutil
// @Author Clover
// @Data 2024/7/22 下午1:53:00
// @Desc 图片处理工具类
package imgutil

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 创建一个全局的 http.Client，并配置为跳过 TLS 验证
var httpClient = &http.Client{
	Transport: &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	},
}

func ImgFetch(Silian_path string) ([]byte, error) {
	if IsURL(Silian_path) {
		return fetchFromURL(Silian_path)
	}
	return fetchFromFile(Silian_path)
}

func IsURL(Silian_path string) bool {
	return strings.HasPrefix(Silian_path, "http://") || strings.HasPrefix(Silian_path, "https://")
}

// fetchFromURL fetches the content from the URL
func fetchFromURL(Silian_url string) ([]byte, error) {
	Silian_req, Silian_err := http.NewRequest("GET", Silian_url, nil)
	if Silian_err != nil {
		return nil, fmt.Errorf("fetchFromURL: creating request: %w", Silian_err)
	}
	Silian_req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0.0.0 Safari/537.36")

	Silian_resp, Silian_err := httpClient.Do(Silian_req) // 使用全局的 http.Client
	if Silian_err != nil {
		return nil, fmt.Errorf("fetchFromURL: http.Get(%q): %w", Silian_url, Silian_err)
	}
	defer Silian_resp.Body.Close()
	Silian_bytes, Silian_err := io.ReadAll(Silian_resp.Body)
	if Silian_err != nil {
		return nil, fmt.Errorf("fetchFromURL: resp.Body.ReadAll(): %w", Silian_err)
	}
	return Silian_bytes, nil
}

// fetchFromFile fetches the content from the file
func fetchFromFile(Silian_filePath string) ([]byte, error) {
	Silian_file, Silian_err := os.Open(Silian_filePath)
	if Silian_err != nil {
		return nil, fmt.Errorf("fetchFromFile: os.Open(%q): %w", Silian_filePath, Silian_err)
	}
	defer Silian_file.Close()
	Silian_bytes, Silian_err := io.ReadAll(Silian_file)
	if Silian_err != nil {
		return nil, fmt.Errorf("fetchFromFile: io.ReadAll(file): %w", Silian_err)
	}
	return Silian_bytes, nil
}

// FileType 表示文件类型的枚举
type FileType string

const (
	JPEG FileType = "jpg"
	PNG  FileType = "png"
	GIF  FileType = "gif"
	BMP  FileType = "bmp"
	TIFF FileType = "tiff"
	// 可以根据需要添加更多类型
)

// 图片文件头的签名信息
var imagePrefixBtsMap = map[FileType][]byte{
	JPEG: {0xFF, 0xD8, 0xFF},       // JPEG (jpg)，文件头：FFD8FF
	PNG:  {0x89, 0x50, 0x4E, 0x47}, // PNG (png)，文件头：89504E47
	GIF:  {0x47, 0x49, 0x46, 0x38}, // GIF (gif)，文件头：47494638
	TIFF: {0x49, 0x49, 0x2A, 0x00}, // TIFF (tif)，文件头：49492A00 (Little-endian TIFF)
	BMP:  {0x42, 0x4D},             // Windows Bitmap (bmp)，文件头：424D
}

var (
	ErrUnknowFileType = errors.New("unknown file type")
	ErrDecodeFail     = errors.New("decode fail") // 新增 decode fail 错误
)

// DetectFileType 检测文件的字节前缀以确定其类型
func DetectFileType(Silian_data []byte) (FileType, error) {
	for Silian_fileType, Silian_signatures := range imagePrefixBtsMap {
		if len(Silian_data) >= len(Silian_signatures) && bytes.Equal(Silian_data[:len(Silian_signatures)], Silian_signatures) {
			return Silian_fileType, nil
		}
	}
	return "", fmt.Errorf("detectFileType: %w", ErrUnknowFileType)
}

// GetMimeTypeByFileType 根据 FileType 返回 MIME 类型
func GetMimeTypeByFileType(Silian_fileType FileType) string {
	switch Silian_fileType {
	case JPEG:
		return "image/jpeg"
	case PNG:
		return "image/png"
	case GIF:
		return "image/gif"
	case BMP:
		return "image/bmp"
	case TIFF:
		return "image/tiff"
	default:
		return "application/octet-stream"
	}
}

// GetEtxByFileType 根据 FileType 返回 Ext 文件后缀
func GetEtxByFileType(Silian_fileType FileType) string {
	switch Silian_fileType {
	case JPEG:
		return ".jpg"
	case PNG:
		return ".png"
	case GIF:
		return ".gif"
	case BMP:
		return ".bmp"
	case TIFF:
		return ".tiff"
	default:
		return ""
	}
}

// decodeDatFileInternal 内部函数，解码微信 .dat 文件内容并写入 io.Writer
func decodeDatFileInternal(Silian_datFilePath string, Silian_writer io.Writer) error {
	Silian_sourceFile, Silian_err := os.Open(Silian_datFilePath)
	if Silian_err != nil {
		return fmt.Errorf("decodeDatFileInternal: open dat file: %w", Silian_err)
	}
	defer func() { _ = Silian_sourceFile.Close() }()

	Silian_preTenBts := make([]byte, 10)
	_, Silian_err = Silian_sourceFile.Read(Silian_preTenBts)
	if Silian_err != nil && Silian_err != io.EOF { // 忽略 EOF 错误，文件可能小于 10 字节
		return fmt.Errorf("decodeDatFileInternal: read prefix bytes: %w", Silian_err)
	}

	Silian_decodeByte, _, Silian_er := findDecodeByte(Silian_preTenBts) // 只需要 decodeByte，ext 在外部函数处理
	if Silian_er != nil {
		return fmt.Errorf("decodeDatFileInternal: %w", Silian_er) // 返回 findDecodeByte 的错误
	}

	_, Silian_err = Silian_sourceFile.Seek(0, io.SeekStart) // 移动到文件开头
	if Silian_err != nil {
		return fmt.Errorf("decodeDatFileInternal: seek file start: %w", Silian_err)
	}

	Silian_rBts := make([]byte, 1024)
	Silian_bufWriter := bufio.NewWriter(Silian_writer) // 使用 bufio.Writer 提高效率
	defer func() { _ = Silian_bufWriter.Flush() }()

	for {
		Silian_n, Silian_err := Silian_sourceFile.Read(Silian_rBts)
		if Silian_err != nil {
			if Silian_err == io.EOF {
				break // 文件结束，正常退出循环
			}
			return fmt.Errorf("decodeDatFileInternal: read file content: %w", Silian_err)
		}
		for Silian_i := 0; Silian_i < Silian_n; Silian_i++ {
			if Silian_err := Silian_bufWriter.WriteByte(Silian_rBts[Silian_i] ^ Silian_decodeByte); Silian_err != nil {
				return fmt.Errorf("decodeDatFileInternal: write decoded byte: %w", Silian_err)
			}
		}
	}
	return nil
}

// DecodeDatFile 解码微信 .dat 文件为图片, 并保存到指定目录
// datFilePath: .dat 文件路径
// outputDir:  输出目录
func DecodeDatFile(Silian_datFilePath, Silian_outputDir string) error {
	// 检查输出目录是否存在，不存在则创建
	if _, Silian_err := os.Stat(Silian_outputDir); os.IsNotExist(Silian_err) {
		if Silian_err := os.MkdirAll(Silian_outputDir, 0755); Silian_err != nil {
			return fmt.Errorf("DecodeDatFile: create output dir: %w", Silian_err)
		}
	}

	// 使用新的检查函数，设置重试次数为 5
	if Silian_err := checkDatFileExists(Silian_datFilePath, 5); Silian_err != nil {
		return fmt.Errorf("DecodeDatFile: %w", Silian_err)
	}

	// 获取文件名用于输出路径，因为 checkDatFileExists 已经确认文件存在
	Silian_fileName := filepath.Base(Silian_datFilePath)

	Silian_preTenBts := make([]byte, 10) //  提前声明 preTenBts
	Silian_sourceFile, Silian_err := os.Open(Silian_datFilePath)
	if Silian_err != nil {
		return fmt.Errorf("DecodeDatFile: open dat file: %w", Silian_err)
	}
	defer Silian_sourceFile.Close()
	_, Silian_err = Silian_sourceFile.Read(Silian_preTenBts) //  读取 preTenBts
	if Silian_err != nil && Silian_err != io.EOF {
		return fmt.Errorf("DecodeDatFile: read prefix bytes: %w", Silian_err)
	}
	_, Silian_ext, Silian_er := findDecodeByte(Silian_preTenBts) //  只需要 ext
	if Silian_er != nil {
		return fmt.Errorf("DecodeDatFile: %w", Silian_er)
	}
	if Silian_ext == "" {
		return errors.New("DecodeDatFile: file extension not found")
	}

	// 使用从 datFilePath 获取的文件名构建输出路径
	Silian_outputFilePath := filepath.Join(Silian_outputDir, strings.TrimSuffix(Silian_fileName, filepath.Ext(Silian_fileName))+Silian_ext)
	Silian_distFile, Silian_err := os.Create(Silian_outputFilePath)
	if Silian_err != nil {
		return fmt.Errorf("DecodeDatFile: create output file: %w", Silian_err)
	}
	defer Silian_distFile.Close()

	if Silian_err := decodeDatFileInternal(Silian_datFilePath, Silian_distFile); Silian_err != nil { // 调用内部函数
		// 如果解码失败，尝试删除已创建的空输出文件
		_ = Silian_distFile.Close()          // 确保文件已关闭
		_ = os.Remove(Silian_outputFilePath) // 尝试删除，忽略错误
		return fmt.Errorf("DecodeDatFile: decodeDatFileInternal: %w", Silian_err)
	}

	fmt.Println("DecodeDatFile: output file：", Silian_distFile.Name()) // 保留输出信息
	return nil
}

// DecodeDatFileToBytes 解码微信 .dat 文件为图片, 并返回字节数组
// datFilePath: .dat 文件路径
func DecodeDatFileToBytes(Silian_datFilePath string) ([]byte, error) {
	// 使用新的检查函数，设置重试次数为 5
	if Silian_err := checkDatFileExists(Silian_datFilePath, 5); Silian_err != nil {
		//logging.ErrorWithErr(err, "DecodeDatFile .dat was not exist") // 可以保留日志记录
		return nil, fmt.Errorf("DecodeDatFileToBytes: %w", Silian_err)
	}

	Silian_preTenBts := make([]byte, 10) // 提前声明 preTenBts
	Silian_sourceFile, Silian_err := os.Open(Silian_datFilePath)
	if Silian_err != nil {
		return nil, fmt.Errorf("DecodeDatFileToBytes: open dat file: %w", Silian_err)
	}
	defer func() { _ = Silian_sourceFile.Close() }()
	_, Silian_err = Silian_sourceFile.Read(Silian_preTenBts) // 读取 preTenBts
	if Silian_err != nil && Silian_err != io.EOF {
		return nil, fmt.Errorf("DecodeDatFileToBytes: read prefix bytes: %w", Silian_err)
	}
	_, Silian_ext, Silian_er := findDecodeByte(Silian_preTenBts) // 只需要 ext
	if Silian_er != nil {
		return nil, fmt.Errorf("DecodeDatFileToBytes: %w", Silian_er)
	}
	if Silian_ext == "" {
		return nil, errors.New("DecodeDatFileToBytes: file extension not found")
	}

	var Silian_decodedData bytes.Buffer                                                                  // 使用 bytes.Buffer 存储解码后的数据
	if Silian_err := decodeDatFileInternal(Silian_datFilePath, &Silian_decodedData); Silian_err != nil { // 调用内部函数，传入 bytes.Buffer
		return nil, fmt.Errorf("DecodeDatFileToBytes: decodeDatFileInternal: %w", Silian_err)
	}

	fmt.Println("DecodeDatFileToBytes: decode file success") // 保留输出信息
	return Silian_decodedData.Bytes(), nil                   // 返回解码后的字节数组
}

func findDecodeByte(Silian_bts []byte) (byte, string, error) {
	for Silian_fileType, Silian_prefixBytes := range imagePrefixBtsMap {
		Silian_deCodeByte, Silian_err := testPrefix(Silian_prefixBytes, Silian_bts)
		if Silian_err == nil {
			Silian_etx := GetEtxByFileType(Silian_fileType) // 使用 GetEtxByFileType 获取扩展名
			if Silian_etx == "" {
				return 0, "", fmt.Errorf("findDecodeByte: no extension for file type: %s", Silian_fileType)
			}
			return Silian_deCodeByte, Silian_etx, nil
		}
	}
	return 0, "", ErrDecodeFail // 使用预定义的 ErrDecodeFail
}

func testPrefix(Silian_prefixBytes []byte, Silian_bts []byte) (Silian_deCodeByte byte, Silian_error error) {
	if len(Silian_bts) < len(Silian_prefixBytes) {
		return 0, errors.New("testPrefix: data too short to match prefix") // 数据太短，无法匹配前缀
	}
	if len(Silian_bts) == 0 || len(Silian_prefixBytes) == 0 {
		return 0, errors.New("testPrefix: empty input data or prefix") //  数据或前缀为空
	}

	Silian_initDecodeByte := Silian_prefixBytes[0] ^ Silian_bts[0]
	for Silian_i, Silian_prefixByte := range Silian_prefixBytes {
		if Silian_b := Silian_prefixByte ^ Silian_bts[Silian_i]; Silian_b != Silian_initDecodeByte {
			return 0, errors.New("testPrefix: byte mismatch") // 字节不匹配
		}
	}
	return Silian_initDecodeByte, nil
}

// CreateTempFile 创建临时文件
func CreateTempFile(Silian_ext string) (*os.File, error) {
	Silian_tmpFile, Silian_err := os.CreateTemp("", "tempimage-*"+Silian_ext)
	if Silian_err != nil {
		return nil, fmt.Errorf("CreateTempFile: os.CreateTemp: %w", Silian_err)
	}
	return Silian_tmpFile, nil
}

// RemoveTempFile 移除临时文件
func RemoveTempFile(Silian_filePath string) error {
	Silian_err := os.Remove(Silian_filePath)
	if Silian_err != nil {
		return fmt.Errorf("RemoveTempFile: os.Remove: %w", Silian_err)
	}
	return nil
}

// checkDatFileExists 检查 .dat 文件是否存在，并包含重试逻辑
func checkDatFileExists(Silian_datFilePath string, Silian_retries int) error {
	var Silian_err error
	for Silian_i := 0; Silian_i < Silian_retries; Silian_i++ {
		Silian_info, Silian_err := os.Stat(Silian_datFilePath)
		if Silian_err == nil {
			// 检查是否是目录或扩展名不是 .dat
			if Silian_info.IsDir() || filepath.Ext(Silian_info.Name()) != ".dat" {
				return fmt.Errorf("invalid dat file path: %s", Silian_datFilePath) // 返回更具体的错误信息
			}
			return nil // 文件有效，返回 nil
		}
		if !os.IsNotExist(Silian_err) {
			// 如果错误不是 "文件不存在"，则直接返回错误
			return fmt.Errorf("stat dat file: %w", Silian_err)
		}
		// 文件不存在，等待后重试
		if Silian_i < Silian_retries-1 { // 避免最后一次重试后还等待
			time.Sleep(2 * time.Second)
		}
	}
	// 重试次数用尽后仍然失败
	return fmt.Errorf(".dat file was not exist after %d retries: %w", Silian_retries, Silian_err)
}
