package example

import (
	"github.com/flipped-aurora/gin-vue-admin/server/global"
)

// ExaFile defines the structure for a file entity.
type ExaFile struct {
	global.GVA_MODEL // Presumably contains model fields common to all entities, such as ID and timestamps.
	FileName         string
	FileMd5          string         `json:"fileMd5"`      // MD5 checksum of the file for integrity verification.
	FilePath         string         `json:"filePath"`     // The path where the file is stored.
	ExaFileChunk     []ExaFileChunk `json:"exaFileChunk"` // A slice of file chunks related to this file.
	ChunkTotal       int            // The total number of chunks that the file is divided into.
	IsFinish         bool           // Indicates whether the file upload (or processing) is complete.
}

// ExaFileChunk defines the structure for a file chunk entity.
type ExaFileChunk struct {
	global.GVA_MODEL        // Presumably contains model fields common to all entities.
	ExaFileID        uint   `json:"exaFileId"`       // The ID of the file to which this chunk belongs.
	FileChunkNumber  int    `json:"fileChunkNumber"` // The sequence number of the chunk within the file.
	FileChunkPath    string `json:"fileChunkPath"`   // The path where this chunk is stored.
}
