// Copyright 2019 smallnest. All rights reserved.
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package ringbuffer

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"
)

var (
	// ErrTooMuchDataToWrite is returned when the data to write is more than the buffer size.
	ErrTooMuchDataToWrite = errors.New("too much data to write")

	// ErrIsFull is returned when the buffer is full and not blocking.
	ErrIsFull = errors.New("ringbuffer is full")

	// ErrIsEmpty is returned when the buffer is empty and not blocking.
	ErrIsEmpty = errors.New("ringbuffer is empty")

	// ErrIsNotEmpty is returned when the buffer is not empty and not blocking.
	ErrIsNotEmpty = errors.New("ringbuffer is not empty")

	// ErrAcquireLock is returned when the lock is not acquired on Try operations.
	ErrAcquireLock = errors.New("unable to acquire lock")

	// ErrWriteOnClosed is returned when write on a closed ringbuffer.
	ErrWriteOnClosed = errors.New("write on closed ringbuffer")

	// ErrReaderClosed is returned when a ReadClosed closed the ringbuffer.
	ErrReaderClosed = errors.New("reader closed")

	// ErrReset is returned when Reset() is called, causing pending operations to abort.
	ErrReset = errors.New("reset called")
)

// RingBuffer is a circular buffer that implements io.ReaderWriter interface.
// It operates like a buffered pipe, where data is written to a RingBuffer
// and can be read back from another goroutine.
// It is safe to concurrently read and write RingBuffer.
type RingBuffer struct {
	buf        []byte
	size       int
	r          int // next position to read
	w          int // next position to write
	isFull     bool
	err        error
	block      bool
	overwrite  bool          // when true, overwrite old data when buffer is full
	rTimeout   time.Duration // Applies to writes (waits for the read condition)
	wTimeout   time.Duration // Applies to read (wait for the write condition)
	mu         sync.Mutex
	wg         sync.WaitGroup
	readCond   *sync.Cond // Signaled when data has been read.
	writeCond  *sync.Cond // Signaled when data has been written.
	generation int64      // Incremented on Reset() to invalidate current waiters
}

// New returns a new RingBuffer whose buffer has the given size.
func New(size int) *RingBuffer { _ = "STUB: not implemented"; return nil }

// NewBuffer returns a new RingBuffer whose buffer is provided.
func NewBuffer(b []byte) *RingBuffer { _ = "STUB: not implemented"; return nil }

// SetBlocking sets the blocking mode of the ring buffer.
// If block is true, Read and Write will block when there is no data to read or no space to write.
// If block is false, Read and Write will return ErrIsEmpty or ErrIsFull immediately.
// By default, the ring buffer is not blocking.
// This setting should be called before any Read or Write operation or after a Reset.
func (r *RingBuffer) SetBlocking(block bool) *RingBuffer { _ = "STUB: not implemented"; return nil }

// SetOverwrite sets the overwrite mode of the ring buffer.
// If overwrite is true, Write operations will overwrite the oldest data when the buffer is full,
// similar to a traditional circular buffer. The read pointer will advance to skip overwritten data.
// If overwrite is false (default), Write will return ErrIsFull or block (if blocking mode is enabled).
func (r *RingBuffer) SetOverwrite(overwrite bool) *RingBuffer {
	_ = "STUB: not implemented"
	return nil
}

// WithCancel sets a context to cancel the ring buffer.
// When the context is canceled, the ring buffer will be closed with the context error.
// A goroutine will be started and run until the provided context is canceled.
func (r *RingBuffer) WithCancel(ctx context.Context) *RingBuffer {
	_ = "STUB: not implemented"
	return nil
}

// WithTimeout will set a blocking read/write timeout.
// If no reads or writes occur within the timeout,
// the ringbuffer will be closed and context.DeadlineExceeded will be returned.
// A timeout of 0 or less will disable timeouts (default).
func (r *RingBuffer) WithTimeout(d time.Duration) *RingBuffer {
	_ = "STUB: not implemented"
	return nil
}

// WithReadTimeout will set a blocking read timeout.
// Reads refers to any call that reads data from the buffer.
// If no writes occur within the timeout,
// the ringbuffer will be closed and context.DeadlineExceeded will be returned.
// A timeout of 0 or less will disable timeouts (default).
func (r *RingBuffer) WithReadTimeout(d time.Duration) *RingBuffer {
	_ = "STUB: not implemented"

	// Read operations wait for writes to complete,
	// therefore we set the wTimeout.
	return nil
}

// WithWriteTimeout will set a blocking write timeout.
// Write refers to any call that writes data into the buffer.
// If no reads occur within the timeout,
// the ringbuffer will be closed and context.DeadlineExceeded will be returned.
// A timeout of 0 or less will disable timeouts (default).
func (r *RingBuffer) WithWriteTimeout(d time.Duration) *RingBuffer {
	_ = "STUB: not implemented"

	// Write operations wait for reads to complete,
	// therefore we set the rTimeout.
	return nil
}

func (r *RingBuffer) setErr(err error, locked bool) error { _ = "STUB: not implemented"; return nil }

// Internal errors are transient

func (r *RingBuffer) readErr(locked bool) error { _ = "STUB: not implemented"; return nil }

// Read reads up to len(p) bytes into p. It returns the number of bytes read (0 <= n <= len(p)) and any error encountered.
// Even if Read returns n < len(p), it may use all of p as scratch space during the call.
// If some data is available but not len(p) bytes, Read conventionally returns what is available instead of waiting for more.
// When Read encounters an error or end-of-file condition after successfully reading n > 0 bytes, it returns the number of bytes read.
// It may return the (non-nil) error from the same call or return the error (and n == 0) from a subsequent call.
// Callers should always process the n > 0 bytes returned before considering the error err.
// Doing so correctly handles I/O errors that happen after reading some bytes and also both of the allowed EOF behaviors.
func (r *RingBuffer) Read(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// Record the generation before waiting. If Reset() increments the generation,
// we will detect it after waking up and continue waiting (as if nothing happened).

// If generation changed, Reset() happened while we were waiting.
// Go back to waiting - the buffer was reset and we should continue as normal.

// TryRead read up to len(p) bytes into p like Read, but it is never blocking.
// If it does not succeed to acquire the lock, it returns ErrAcquireLock.
func (r *RingBuffer) TryRead(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// copyFromBuffer copies data from the ring buffer to dst without modifying the read pointer.
// Returns the number of bytes copied. Does not check for errors.
func (r *RingBuffer) copyFromBuffer(dst []byte) int { _ = "STUB: not implemented"; return 0 }

func (r *RingBuffer) read(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// Returns true if a read may have happened.
// Returns false if waited longer than rTimeout.
// Must be called when locked and returns locked.
func (r *RingBuffer) waitRead() (ok bool) { _ = "STUB: not implemented"; return false }

//nolint errcheck

// ReadByte reads and returns the next byte from the input or ErrIsEmpty.
func (r *RingBuffer) ReadByte() (b byte, err error) { _ = "STUB: not implemented"; return 0, nil }

// Record the generation before waiting. If Reset() increments the generation,
// we will detect it after waking up and continue waiting.

// If generation changed, Reset() happened while we were waiting.
// Go back to waiting - the buffer was reset.

// checkWriteErr checks if the buffer has an error that should prevent writes.
// Returns the appropriate error to return (nil if write can proceed).
// Must be called with mutex held.
func (r *RingBuffer) checkWriteErr() error { _ = "STUB: not implemented"; return nil }

// Write writes len(p) bytes from p to the underlying buf.
// It returns the number of bytes written from p (0 <= n <= len(p))
// and any error encountered that caused the write to stop early.
// If blocking n < len(p) will be returned only if an error occurred.
// Write returns a non-nil error if it returns n < len(p).
// Write will not modify the slice data, even temporarily.
func (r *RingBuffer) Write(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// Record the generation before waiting. If Reset() increments the generation,
// we will detect it after waking up and continue waiting.

// If generation changed, Reset() happened while we were waiting.
// Go back to waiting - the buffer was reset.

// waitWrite will wait for a write event.
// Returns true if a write may have happened.
// Returns false if waited longer than wTimeout.
// Must be called when locked and returns locked.
func (r *RingBuffer) waitWrite() (ok bool) { _ = "STUB: not implemented"; return false }

//nolint errcheck

// ReadFrom will fulfill the write side of the ringbuffer.
// This will do writes directly into the buffer,
// therefore avoiding a mem-copy when using the Write.
//
// ReadFrom will not automatically close the buffer even after returning.
// For that call CloseWriter().
//
// ReadFrom reads data from r until EOF or error.
// The return value n is the number of bytes read.
// Any error except EOF encountered during the read is also returned,
// and the error will cause the Read side to fail as well.
// ReadFrom only available in blocking mode.
func (r *RingBuffer) ReadFrom(rd io.Reader) (n int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Wait for a read

// Calculate available space to read into

// After reader, read until end of buffer

// Before reader, read until reader.

// Pointers are corrupted, return error to prevent panic

// Update write pointer with proper wrap-around using modulo

// We do not close.

// WriteTo writes data to w until there's no more data to write or
// when an error occurs. The return value n is the number of bytes
// written. Any error encountered during the write is also returned.
//
// If a non-nil error is returned the write side will also see the error.
func (r *RingBuffer) WriteTo(w io.Writer) (n int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Don't write more than half, to unblock reads earlier.

// But write at least 8K if possible

// Wait for a write to make space

// After writer, we can write until end of buffer

// Before reader, we can read until writer.

// Unlock while reading

// Copy will pipe all data from the reader to the writer through the ringbuffer.
// The ringbuffer will switch to blocking mode.
// Reads and writes will be done async.
// No internal mem-copies are used for the transfer.
//
// Calling CloseWithError will cancel the transfer and make the function return when
// any ongoing reads or writes have finished.
//
// Calling Read or Write functions concurrently with running this will lead to unpredictable results.
func (r *RingBuffer) Copy(dst io.Writer, src io.Reader) (written int64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

//nolint errcheck

// TryWrite writes len(p) bytes from p to the underlying buf like Write, but it is not blocking.
// If it does not succeed to acquire the lock, it returns ErrAcquireLock.
func (r *RingBuffer) TryWrite(p []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (r *RingBuffer) write(p []byte) (n int, err error) {
	_ = "STUB: not implemented"
	// In overwrite mode, we always allow writing by discarding old data
	return 0, nil
}

// Buffer is full, no space available

// If we need more space than available, discard old data

// Advance read pointer to make room

// If buffer was full, it's no longer full after advancing read pointer

// WriteByte writes one byte into buffer, and returns ErrIsFull if the buffer is full.
func (r *RingBuffer) WriteByte(c byte) error { _ = "STUB: not implemented"; return nil }

// Record the generation before waiting. If Reset() increments the generation,
// we will detect it after waking up and continue waiting.

// If generation changed, Reset() happened while we were waiting.
// Go back to waiting - the buffer was reset.

// TryWriteByte writes one byte into buffer without blocking.
// If it does not succeed to acquire the lock, it returns ErrAcquireLock.
func (r *RingBuffer) TryWriteByte(c byte) error { _ = "STUB: not implemented"; return nil }

func (r *RingBuffer) writeByte(c byte) error { _ = "STUB: not implemented"; return nil }

// In overwrite mode, discard the oldest byte and write the new one

// Length returns the number of bytes that can be read without blocking.
func (r *RingBuffer) Length() int { _ = "STUB: not implemented"; return 0 }

// Capacity returns the size of the underlying buffer.
func (r *RingBuffer) Capacity() int {
	_ = "STUB: not implemented"

	// Free returns the number of bytes that can be written without blocking.
	return 0
}

func (r *RingBuffer) Free() int { _ = "STUB: not implemented"; return 0 }

// WriteString writes the contents of the string s to buffer, which accepts a slice of bytes.
func (r *RingBuffer) WriteString(s string) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Bytes returns all available read bytes.
// It does not move the read pointer and only copy the available data.
// If the dst is big enough, it will be used as destination,
// otherwise a new buffer will be allocated.
func (r *RingBuffer) Bytes(dst []byte) []byte { _ = "STUB: not implemented"; return nil }

// IsFull returns true when the ringbuffer is full.
func (r *RingBuffer) IsFull() bool { _ = "STUB: not implemented"; return false }

// IsEmpty returns true when the ringbuffer is empty.
func (r *RingBuffer) IsEmpty() bool { _ = "STUB: not implemented"; return false }

// CloseWithError closes the writer; reads will return
// no bytes and the error err, or EOF if err is nil.
//
// CloseWithError never overwrites the previous error if it exists
// and always returns nil.
func (r *RingBuffer) CloseWithError(err error) { _ = "STUB: not implemented"; return }

//nolint errcheck

// CloseWriter closes the writer.
// Reads will return any remaining bytes and io.EOF.
func (r *RingBuffer) CloseWriter() { _ = "STUB: not implemented"; return }

//nolint errcheck

// Flush waits for the buffer to be empty and fully read.
// If not blocking ErrIsNotEmpty will be returned if the buffer still contains data.
func (r *RingBuffer) Flush() error { _ = "STUB: not implemented"; return nil }

// Reset the read pointer and writer pointer to zero.
func (r *RingBuffer) Reset() { _ = "STUB: not implemented"; return }

// In blocking mode, increment generation to invalidate current waiters.
// They will wake up, see the generation changed, and go back to waiting.
// This makes Reset() transparent to waiters - they continue waiting as if nothing happened.
//
// Note: We don't wait for wg.Wait() in blocking mode since waiters may
// block indefinitely. The generation mechanism ensures they handle the reset correctly.

// In non-blocking mode, set error to return immediately to any readers/writers.
//nolint errcheck

// Unlock the mutex so readers/writers can finish.

// WriteCloser returns a WriteCloser that writes to the ring buffer.
// When the returned WriteCloser is closed, it will wait for all data to be read before returning.
func (r *RingBuffer) WriteCloser() io.WriteCloser {
	_ = "STUB: not implemented"
	return *new(io.WriteCloser)
}

type writeCloser struct {
	*RingBuffer
}

// Close provides a close method for the WriteCloser.
func (wc *writeCloser) Close() error { _ = "STUB: not implemented"; return nil }

// ReadCloser returns a io.ReadCloser that reads to the ring buffer.
// When the returned ReadCloser is closed, ErrReaderClosed will be returned on any writes done afterwards.
func (r *RingBuffer) ReadCloser() io.ReadCloser {
	_ = "STUB: not implemented"
	return *new(io.ReadCloser)
}

type readCloser struct {
	*RingBuffer
}

// Close provides a close method for the ReadCloser.
func (rc *readCloser) Close() error { _ = "STUB: not implemented"; return nil }

// Peek reads up to len(p) bytes into p without moving the read pointer.
func (r *RingBuffer) Peek(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func (r *RingBuffer) peek(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }
