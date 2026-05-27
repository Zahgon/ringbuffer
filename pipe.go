// Copyright 2019 smallnest. All rights reserved. //nolint:lll
// Use of this source code is governed by a MIT-style
// license that can be found in the LICENSE file.

package ringbuffer

// Pipe creates an asynchronous in-memory pipe compatible with io.Pipe
// It can be used to connect code expecting an [io.Reader]
// with code expecting an [io.Writer].
//
// Reads and Writes will go to the ring buffer.
// Writes will complete as long as the data fits within the ring buffer.
// Reads will attempt to satisfy reads with data from the ring buffer.
// Only if the ring buffer is empty will the read block.
//
// It is safe (and intended) to call Read and Write in parallel with each other or with Close.
func (r *RingBuffer) Pipe() (*PipeReader, *PipeWriter) { _ = "STUB: not implemented"; return nil, nil }

// A PipeReader is the read half of a pipe.
type PipeReader struct{ pipe *RingBuffer }

// Read implements the standard Read interface:
// it reads data from the pipe, blocking until a writer
// arrives or the write end is closed.
// If the write end is closed with an error, that error is
// returned as err; otherwise err is io.EOF.
func (r *PipeReader) Read(data []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0,

		// Close closes the reader; subsequent writes to the
		// write half of the pipe will return the error [io.ErrClosedPipe].
		nil
}

func (r *PipeReader) Close() error { _ = "STUB: not implemented"; return nil }

//nolint:errcheck

// CloseWithError closes the reader; subsequent writes
// to the write half of the pipe will return the error err.
//
// CloseWithError never overwrites the previous error if it exists
// and always returns nil.
func (r *PipeReader) CloseWithError(err error) error { _ = "STUB: not implemented"; return nil }

//nolint:errcheck

// A PipeWriter is the write half of a pipe.
type PipeWriter struct{ pipe *RingBuffer }

// Write implements the standard Write interface:
// it writes data to the pipe.
// The Write will block until all data has been written to the ring buffer.
// If the read end is closed with an error, that err is
// returned as err; otherwise err is [io.ErrClosedPipe].
func (w *PipeWriter) Write(data []byte) (n int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Replace error.

// Close closes the writer; subsequent reads from the
// read half of the pipe will return no bytes and EOF.
func (w *PipeWriter) Close() error { _ = "STUB: not implemented"; return nil }

//nolint:errcheck

// CloseWithError closes the writer; subsequent reads from the
// read half of the pipe will return no bytes and the error err,
// or EOF if err is nil.
//
// CloseWithError never overwrites the previous error if it exists
// and always returns nil.
func (w *PipeWriter) CloseWithError(err error) error { _ = "STUB: not implemented"; return nil }

//nolint:errcheck
