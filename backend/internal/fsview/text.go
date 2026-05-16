package fsview

import (
	"bytes"
	"io"
	"os"
)

const maxMagicBytes = 512

func IsTextFile(filename string, data []byte) bool {
	if hasTextExtension(filename) {
		return true
	}
	return hasTextMagicBytes(data)
}

func hasTextExtension(filename string) bool {
	for ext := range textExtensions {
		if len(filename) >= len(ext) && filename[len(filename)-len(ext):] == ext {
			return true
		}
	}
	return false
}

func hasTextMagicBytes(data []byte) bool {
	if len(data) == 0 {
		return false
	}

	dataLen := len(data)
	if dataLen > maxMagicBytes {
		dataLen = maxMagicBytes
	}

	for _, magic := range textMagicBytes {
		if len(magic) <= dataLen {
			if bytes.HasPrefix(data[:dataLen], magic) {
				return true
			}
		}
	}

	return isLikelyText(data[:dataLen])
}

func isLikelyText(data []byte) bool {
	 printable := 0
	 nonPrintable := 0

	 for _, b := range data {
		 if b == '\n' || b == '\r' || b == '\t' {
			 continue
		 }
		 if (b >= 32 && b <= 126) || (b >= 128 && b <= 255) {
			 printable++
		 } else {
			 nonPrintable++
		 }
	 }

	 total := printable + nonPrintable
	 if total == 0 {
		 return false
	 }

	 return float64(nonPrintable)/float64(total) < 0.1
}

func ReadFileContent(filepath string, maxSize int64) ([]byte, string, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, "", err
	}

	if info.Size() > maxSize {
		buf := make([]byte, maxSize)
		n, err := file.Read(buf)
		if err != nil && err != io.EOF {
			return nil, "", err
		}
		buf = buf[:n]

		contentType := "binary"
		if IsTextFile(info.Name(), buf) {
			contentType = "text"
		}

		return buf, contentType, nil
	}

	data := make([]byte, info.Size())
	_, err = file.Read(data)
	if err != nil && err != io.EOF {
		return nil, "", err
	}

	contentType := "binary"
	if IsTextFile(info.Name(), data) {
		contentType = "text"
	}

	return data, contentType, nil
}