package items

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/samber/lo"

	domain "github.com/omkar273/snipple/server/internal/domain/items"
	"github.com/omkar273/snipple/server/internal/domain/ports"
	ierr "github.com/omkar273/snipple/server/internal/errors"
	"github.com/omkar273/snipple/server/pkg/media"
)

const (
	maxFrames     = 3
	maxAudioBytes = 25 << 20
	maxFrameBytes = 5 << 20
	sniffBytes    = 512
)

//nolint:gochecknoglobals // closed sets of sniffed types
var (
	frameExts  = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}
	audioTypes = []string{"video/mp4", "video/webm", "application/ogg"}
)

type Part struct {
	Body io.ReadSeeker
	Size int64
}

type UploadInput struct {
	CreateInput

	Audio  *Part
	Frames []Part
}

func (s *Saver) Upload(ctx context.Context, userID uuid.UUID, in UploadInput) (domain.Card, ports.SaveResult, error) {
	exts, err := checkParts(in)
	if err != nil {
		return domain.Card{}, ports.SaveResult{}, err
	}

	return s.create(ctx, userID, saveInput{
		CreateInput: in.CreateInput, HasAudio: in.Audio != nil, Frames: len(in.Frames),
		writeMedia: func(itemID string) error { return s.writeMedia(ctx, itemID, in, exts) },
	})
}

func checkParts(in UploadInput) ([]string, error) {
	switch {
	case len(in.Frames) > maxFrames:
		return nil, ierr.New(ierr.CodeTooManyFrames, "at most 3 frames per upload")
	case in.Audio != nil && in.Audio.Size > maxAudioBytes:
		return nil, ierr.New(ierr.CodeAudioTooLarge, "audio is over 25 MB")
	case lo.ContainsBy(in.Frames, func(f Part) bool { return f.Size > maxFrameBytes }):
		return nil, ierr.New(ierr.CodeFrameTooLarge, "a frame is over 5 MB")
	}

	if in.Audio != nil {
		if err := checkAudio(in.Audio.Body); err != nil {
			return nil, err
		}
	}

	return frameExtensions(in.Frames)
}

func checkAudio(r io.ReadSeeker) error {
	head, err := sniff(r)
	if err != nil {
		return err
	}

	if !isAudio(head) {
		return ierr.New(ierr.CodeUnsupportedMedia, "audio must be an audio or MP4 file")
	}

	return nil
}

func frameExtensions(frames []Part) ([]string, error) {
	exts := make([]string, 0, len(frames))

	for _, f := range frames {
		head, err := sniff(f.Body)
		if err != nil {
			return nil, err
		}

		ext, ok := frameExts[http.DetectContentType(head)]
		if !ok {
			return nil, ierr.New(ierr.CodeUnsupportedMedia, "frames must be JPEG, PNG or WebP images")
		}

		exts = append(exts, ext)
	}

	return exts, nil
}

func sniff(r io.ReadSeeker) ([]byte, error) {
	head := make([]byte, sniffBytes)

	n, err := io.ReadFull(r, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read upload head: %w", err)
	}

	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("rewind upload: %w", err)
	}

	return head[:n], nil
}

func isAudio(head []byte) bool {
	t := http.DetectContentType(head)

	return strings.HasPrefix(t, "audio/") || lo.Contains(audioTypes, t) || (len(head) >= 8 && bytes.Equal(head[4:8], []byte("ftyp")))
}

func (s *Saver) writeMedia(ctx context.Context, itemID string, in UploadInput, exts []string) error {
	if in.Audio != nil {
		if err := s.put(ctx, "items/"+itemID+"/upload-audio", in.Audio.Body, maxAudioBytes, ierr.CodeAudioTooLarge); err != nil {
			return err
		}
	}

	for i, f := range in.Frames {
		if err := s.put(ctx, fmt.Sprintf("items/%s/frame-%d.%s", itemID, i+1, exts[i]), f.Body, maxFrameBytes, ierr.CodeFrameTooLarge); err != nil {
			return err
		}
	}

	return nil
}

func (s *Saver) put(ctx context.Context, key string, r io.Reader, maxBytes int64, tooLarge ierr.Code) error {
	_, err := s.store.Put(ctx, key, r, maxBytes)
	if errors.Is(err, media.ErrTooLarge) {
		return ierr.Wrap(err, tooLarge, "upload is too large")
	}

	return err //nolint:wrapcheck // an unclassified storage error is a generic 500
}
