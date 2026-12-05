package file

import (
    "context"
    "fmt"
    "io"
    "os"
    "path/filepath"
    "time"

    filepb "github.com/JawherKl/grpc-file-sharing/proto/file"
    metapb "github.com/JawherKl/grpc-file-sharing/proto/metadata"
)

type Server struct {
    filepb.UnimplementedFileServiceServer
    MetadataClient metapb.MetadataServiceClient
}

func (s *Server) Upload(stream filepb.FileService_UploadServer) error {
    var (
        file      *os.File
        totalSize int64
        filename  string
        userID    string
    )

    for {
        chunk, err := stream.Recv()
        if err == io.EOF {
            return s.finishUpload(stream, file, filename, userID, totalSize)
        }
        if err != nil {
            return err
        }

        if file == nil {
            file, filename, userID, err = createUploadFile(chunk)
            if err != nil {
                return sendUploadStatus(stream, false, "Failed to create file: "+err.Error())
            }
        }

        written, err := file.Write(chunk.Content)
        if err != nil {
            return sendUploadStatus(stream, false, "Failed to write chunk: "+err.Error())
        }
        totalSize += int64(written)
    }
}

func createUploadFile(chunk *filepb.FileChunk) (*os.File, string, string, error) {
    filename := chunk.Filename
    userID := chunk.UserId
    uploadDir := filepath.Join("uploads", userID)

    if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
        return nil, filename, userID, err
    }

    file, err := os.Create(filepath.Join(uploadDir, filename))
    return file, filename, userID, err
}

func (s *Server) finishUpload(stream filepb.FileService_UploadServer, file *os.File, filename, userID string, totalSize int64) error {
    if file == nil {
        return sendUploadStatus(stream, false, "No file received")
    }

    if err := file.Close(); err != nil {
        return sendUploadStatus(stream, false, "Failed to close file: "+err.Error())
    }

    metadata := &metapb.FileMetadata{
        UserId:     userID,
        Filename:   filename,
        Size:       totalSize,
        UploadedAt: time.Now().Format(time.RFC3339),
    }

    if _, err := s.MetadataClient.SaveMetadata(context.Background(), metadata); err != nil {
        return sendUploadStatus(stream, false, fmt.Sprintf("File saved, but failed to store metadata: %v", err))
    }

    return sendUploadStatus(stream, true, "File uploaded and metadata saved successfully")
}

func sendUploadStatus(stream filepb.FileService_UploadServer, success bool, message string) error {
    return stream.SendAndClose(&filepb.UploadStatus{
        Success: success,
        Message: message,
    })
}
