package utils

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"io"
)

func DecompressMessage(compressedData string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(compressedData)
	if err != nil {
		return nil, err
	}

	gr, err := gzip.NewReader(bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	defer gr.Close()

	readData, err := io.ReadAll(gr)
	if err != nil {
		return nil, err
	}
	return readData, nil
}

// Decompress on receiver side
func DecompressMessageToType[T any](compressedData string, dataType T) (T, error) {
	dec, err := DecompressMessage(compressedData)
	if err != nil {
		return dataType, err
	}
	err = json.Unmarshal(dec, &dataType)
	return dataType, err
}

func CompressMessage(data interface{}) (string, error) {
	// Convert to JSON bytes
	jsonData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	// Compress using gzip
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write(jsonData); err != nil {
		return "", err
	}
	if err := gz.Close(); err != nil {
		return "", err
	}

	// Convert to base64 for safe transmission
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}
