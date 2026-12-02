package main

import (
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
)

type WAL struct {
	file *os.File
}

func OpenWAL(path string) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err !=nil {
		return nil, err
	}
	return &WAL{file: f}, nil
}

func (w *WAL) Append(key, value string) error {
	kBytes := []byte(key)
	vBytes := []byte(value)

	//Header : 4 bytes CRC32
	buf := make([]byte, 12+len(kBytes)+len(vBytes))
	binary.LittleEndian.PutUint32(buf[4:8], uint32(len(kBytes)))
	binary.LittleEndian.PutUint32(buf[8:12], uint32(len(vBytes)))
	copy(buf[12:12+len(kBytes)], kBytes)
	copy(buf[12+len(kBytes):], vBytes)

	checksum := crc32.ChecksumIEEE(buf[4:])
	binary.LittleEndian.PutUint32(buf[0:4], checksum)

	_, err := w.file.Write(buf)
	if err != nil {
		return err
	}
	return w.file.Sync()
}

func (w *WAL) Recover() (map[string]string, error) {
	if _, err := w.file.Seek(0, io.SeekStart); err !=nil{
		return nil, err
	}

	data := make(map[string]string)
	header :=make([]byte, 12)

	for {

		_, err := io.ReadFull(w.file, header)
		if err == io.EOF || err == io.ErrUnexpectedEOF  {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("corrupted WAL header: %w", err)
		}

		expectedCRC := binary.LittleEndian.Uint32(header[0:4])
		kLen := binary.LittleEndian.Uint32(header[4:8])
		vLen := binary.LittleEndian.Uint32(header[8:12])

		payload := make([]byte, kLen+vLen)
		if _, err := io.ReadFull(w.file, payload); err != nil {
			break
		}

		checkBuf := append(header[4:12], payload...)
		if crc32.ChecksumIEEE(checkBuf) != expectedCRC {
			break
		}

		key := string(payload[:kLen])
		val := string(payload[kLen:])
		data[key] = val
	}
	return data, nil
}

func (w *WAL) Close() error {
	return w.file.Close()
}




