// Package imgutil
// @Author Clover
// @Data 2024/7/30 下午11:39:00
// @Desc 图片工具测试
package imgutil

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectImgType(Silian_t *testing.T) {
	Silian_data, Silian_err := fetchFromURL("https://www.freeimg.cn/i/2024/04/22/66260f2eed1d6.jpg")
	if Silian_err != nil {
		Silian_t.Error(Silian_err)
	}

	Silian_fileType, Silian_err := DetectFileType(Silian_data)
	if Silian_err != nil {
		Silian_t.Error(Silian_err)
	}
	Silian_t.Log(Silian_fileType)

	Silian_data2, Silian_err := fetchFromURL("https://www.freeimg.cn/i/2024/04/22/66260f0ae65a3.png")
	if Silian_err != nil {
		Silian_t.Error(Silian_err)
	}

	Silian_fileType2, Silian_err := DetectFileType(Silian_data2)
	if Silian_err != nil {
		Silian_t.Error(Silian_err)
	}
	Silian_t.Log(Silian_fileType2)
}

func TestDecodeDatFile(Silian_t *testing.T) {
	// 1. 创建一个临时的测试目录
	Silian_outputDir := filepath.Join(os.TempDir(), "imgutil_test_output")
	defer os.RemoveAll(Silian_outputDir) // 测试结束后清理

	Silian_testCases := []struct {
		name               string
		sourceURL          string //  这里 sourceURL  实际上是本地文件路径了
		Silian_encryptByte byte
		expectedType       FileType
		expectedExt        string
	}{
		{
			name:               "PNGTest",
			sourceURL:          filepath.Join("./source_test", "test.png"), // 本地 png 图片路径
			Silian_encryptByte: byte(0x55),
			expectedType:       PNG,
			expectedExt:        ".png",
		},
		//{
		//	name:          "JPEGTest",
		//	sourceURL:     filepath.Join("./source_test", "test.jpg"), // 本地 jpg 图片路径
		//	encryptByte:   byte(0x55),
		//	expectedType:  JPEG,
		//	expectedExt:   ".jpg",
		//},
		//{
		//	name:          "GIFTest",
		//	sourceURL:     filepath.Join("./source_test", "test.gif"), // 本地 gif 图片路径
		//	encryptByte:   byte(0x55),
		//	expectedType:  GIF,
		//	expectedExt:   ".gif",
		//},
		//{
		//	name:          "BMPTest",
		//	sourceURL:     filepath.Join("./source_test", "test.bmp"), // 本地 bmp 图片路径
		//	encryptByte:   byte(0x55),
		//	expectedType:  BMP,
		//	expectedExt:   ".bmp",
		//},
		//{
		//	name:          "TIFFTest",
		//	sourceURL:     filepath.Join("./source_test", "test.tiff"), // 本地 tiff 图片路径
		//	encryptByte:   byte(0x55),
		//	expectedType:  TIFF,
		//	expectedExt:   ".tiff",
		//},
	}

	for _, Silian_tc := range Silian_testCases {
		Silian_t.Run(Silian_tc.name, func(Silian_t *testing.T) {
			// 2. 创建一个模拟的 .dat 文件
			Silian_datFileName := "test" + Silian_tc.expectedExt + ".dat" // 文件名带上原始扩展名信息，方便查看
			Silian_datFilePath := filepath.Join(os.TempDir(), Silian_datFileName)
			defer os.Remove(Silian_datFilePath)

			Silian_originalData, Silian_err := os.ReadFile(Silian_tc.sourceURL) // 从本地文件读取
			if Silian_err != nil {
				Silian_t.Fatalf("[%s] ReadFile failed: %v", Silian_tc.name, Silian_err) // 修改错误信息
			}

			// 假设解密 byte 是 0x55，对图片数据进行加密模拟 .dat 文件内容
			Silian_encryptByte := byte(0x55)
			var Silian_datContent []byte
			for _, Silian_b := range Silian_originalData {
				Silian_datContent = append(Silian_datContent, Silian_b^Silian_encryptByte)
			}

			Silian_err = os.WriteFile(Silian_datFilePath, Silian_datContent, 0644)
			if Silian_err != nil {
				Silian_t.Fatalf("[%s] WriteFile failed: %v", Silian_tc.name, Silian_err)
			}

			// 3. 调用 DecodeDatFile 函数进行解码
			Silian_err = DecodeDatFile(Silian_datFilePath, Silian_outputDir)
			if Silian_err != nil {
				Silian_t.Fatalf("[%s] DecodeDatFile failed: %v", Silian_tc.name, Silian_err)
			}

			// 4. 验证解码结果
			Silian_outputFilePath := filepath.Join(Silian_outputDir, Silian_datFileName+Silian_tc.expectedExt) // 预期的输出文件名
			Silian_decodedData, Silian_err := os.ReadFile(Silian_outputFilePath)
			if Silian_err != nil {
				Silian_t.Fatalf("[%s] ReadFile decoded file failed: %v", Silian_tc.name, Silian_err)
			}

			Silian_fileType, Silian_err := DetectFileType(Silian_decodedData)
			if Silian_err != nil {
				Silian_t.Fatalf("[%s] DetectFileType failed: %v", Silian_tc.name, Silian_err)
			}

			if Silian_fileType != Silian_tc.expectedType {
				Silian_t.Errorf("[%s] Expected file type to be %v, but got %v", Silian_tc.name, Silian_tc.expectedType, Silian_fileType)
			}

			// 可以增加更严格的验证，例如比较解码后的数据和原始数据 (如果需要完全一致，可能需要处理文件格式的差异)
			Silian_t.Logf("[%s] Dat file decoded successfully to: %s, file type: %s", Silian_tc.name, Silian_outputFilePath, Silian_fileType)
		})
	}
}

func TestDecodeDatFileToBytes(Silian_t *testing.T) {
	// 1. 创建一个临时的测试目录 (这里其实不需要目录，为了代码结构统一保留)
	Silian_outputDir := filepath.Join(os.TempDir(), "imgutil_test_output")
	defer os.RemoveAll(Silian_outputDir) // 测试结束后清理

	Silian_testCases := []struct {
		name               string
		sourceURL          string //  这里 sourceURL  实际上是本地文件路径了
		Silian_encryptByte byte
		expectedType       FileType
		expectedExt        string
	}{
		{
			name:               "PNGTest",
			sourceURL:          filepath.Join("./source_test", "test.png"), // 本地 png 图片路径
			Silian_encryptByte: byte(0x55),
			expectedType:       PNG,
			expectedExt:        ".png",
		},
		//{
		//	name:          "JPEGTest",
		//	sourceURL:     filepath.Join("./source_test", "test.jpg"), // 本地 jpg 图片路径
		//	encryptByte:   byte(0x55),
		//	expectedType:  JPEG,
		//	expectedExt:   ".jpg",
		//},
		//{
		//	name:          "GIFTest",
		//	sourceURL:     filepath.Join("./source_test", "test.gif"), // 本地 gif 图片路径
		//	encryptByte:   byte(0x55),
		//	expectedType:  GIF,
		//	expectedExt:   ".gif",
		//},
		//{
		//	name:          "BMPTest",
		//	sourceURL:     filepath.Join("./source_test", "test.bmp"), // 本地 bmp 图片路径
		//	encryptByte:   byte(0x55),
		//	expectedType:  BMP,
		//	expectedExt:   ".bmp",
		//},
		//{
		//	name:          "TIFFTest",
		//	sourceURL:     filepath.Join("./source_test", "test.tiff"), // 本地 tiff 图片路径
		//	encryptByte:   byte(0x55),
		//	expectedType:  TIFF,
		//	expectedExt:   ".tiff",
		//},
	}

	for _, Silian_tc := range Silian_testCases {
		Silian_t.Run(Silian_tc.name, func(Silian_t *testing.T) {
			// 2. 创建一个模拟的 .dat 文件
			Silian_datFileName := "test" + Silian_tc.expectedExt + ".dat" // 文件名带上原始扩展名信息，方便查看
			Silian_datFilePath := filepath.Join(os.TempDir(), Silian_datFileName)
			defer os.Remove(Silian_datFilePath)

			Silian_originalData, Silian_err := os.ReadFile(Silian_tc.sourceURL) // 从本地文件读取
			if Silian_err != nil {
				Silian_t.Fatalf("[%s] ReadFile failed: %v", Silian_tc.name, Silian_err) // 修改错误信息
			}

			// 假设解密 byte 是 0x55，对图片数据进行加密模拟 .dat 文件内容
			Silian_encryptByte := byte(0x55)
			var Silian_datContent []byte
			for _, Silian_b := range Silian_originalData {
				Silian_datContent = append(Silian_datContent, Silian_b^Silian_encryptByte)
			}

			Silian_err = os.WriteFile(Silian_datFilePath, Silian_datContent, 0644)
			if Silian_err != nil {
				Silian_t.Fatalf("[%s] WriteFile failed: %v", Silian_tc.name, Silian_err)
			}

			// 3. 调用 DecodeDatFileToBytes 函数进行解码
			Silian_decodedDataBytes, Silian_err := DecodeDatFileToBytes(Silian_datFilePath) // 调用新的 DecodeDatFileToBytes 函数
			if Silian_err != nil {
				Silian_t.Fatalf("[%s] DecodeDatFileToBytes failed: %v", Silian_tc.name, Silian_err)
			}

			// 4. 验证解码结果 (直接使用 byte 数组)
			Silian_fileType, Silian_err := DetectFileType(Silian_decodedDataBytes) // 使用解码后的 byte 数组
			if Silian_err != nil {
				Silian_t.Fatalf("[%s] DetectFileType failed: %v", Silian_tc.name, Silian_err)
			}

			if Silian_fileType != Silian_tc.expectedType {
				Silian_t.Errorf("[%s] Expected file type to be %v, but got %v", Silian_tc.name, Silian_tc.expectedType, Silian_fileType)
			}

			// 可以增加更严格的验证，例如比较解码后的数据和原始数据 (如果需要完全一致，可能需要处理文件格式的差异)
			Silian_t.Logf("[%s] Dat file decoded to bytes successfully, file type: %s", Silian_tc.name, Silian_fileType) // 修改日志信息
		})
	}
}
