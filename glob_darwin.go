// Copyright 2026 Google LLC
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin && cgo

package glob

/*
#include <sys/attr.h>
#include <unistd.h>
#include <string.h>
#include <errno.h>

struct entry_attrs {
	uint32_t len;
	attribute_set_t returned_attrs;
	attrreference_t name_info;
};

// Calls getattrlistbulk on fd, and packs the read filenames as null-terminated
// strings sequentially into buf.
//
// In-place buffer processing:
// Each directory entry record returned by getattrlistbulk takes at least
// 32 + name_len bytes (padded to 4-byte boundaries). Because the raw filename
// of length name_len is strictly smaller than the full record, copying just the
// filename to the beginning of buf will strictly write to memory addresses that
// have already been read and processed. Therefore, in-place string packing is
// 100% memory safe and will never overwrite unparsed records later in buf.
//
// Returns the total number of bytes written to buf, or -1 on error.
// out_errno is set to errno on error.
static int read_dir_names(int fd, char *buf, size_t buf_size, int *out_errno) {
	struct attrlist al;
	memset(&al, 0, sizeof(al));
	al.bitmapcount = ATTR_BIT_MAP_COUNT;
	al.commonattr = ATTR_CMN_NAME;

	*out_errno = 0;

	for (;;) {
		int count = getattrlistbulk(fd, &al, buf, buf_size, 0);
		if (count < 0) {
			*out_errno = errno;
			return -1;
		}
		if (count == 0) {
			return 0;
		}

		char *read_ptr = buf;
		char *write_ptr = buf;
		char *buf_end = buf + buf_size;

		for (int i = 0; i < count; i++) {
			if (read_ptr + sizeof(struct entry_attrs) > buf_end) {
				break;
			}
			struct entry_attrs *entry = (struct entry_attrs *)read_ptr;
			if (entry->len == 0 || read_ptr + entry->len > buf_end) {
				break;
			}

			char *name_ptr = ((char *)&entry->name_info) + entry->name_info.attr_dataoffset;
			uint32_t name_len = entry->name_info.attr_length;

			if (name_ptr >= read_ptr && name_ptr + name_len <= read_ptr + entry->len && name_len > 0) {
				if ((name_len == 2 && name_ptr[0] == '.') ||
				    (name_len == 3 && name_ptr[0] == '.' && name_ptr[1] == '.')) {
					// Skip "." and ".."
				} else {
					memmove(write_ptr, name_ptr, name_len);
					write_ptr[name_len - 1] = '\0';
					write_ptr += name_len;
				}
			}

			read_ptr += entry->len;
		}

		int written = (int)(write_ptr - buf);
		if (written > 0) {
			return written;
		}
	}
}
*/
import "C"

import (
	"io"
	"os"
	"syscall"
	"unsafe"
)

// readdirnames reads a batch of directory entry names from d using getattrlistbulk.
func readdirnames(d *os.File) ([]string, error) {
	fd := C.int(d.Fd())

	// Allocate buffer in Go
	const bufSize = 64 * 1024
	buf := make([]byte, bufSize)

	for {
		var cErrno C.int
		n := int(C.read_dir_names(fd, (*C.char)(unsafe.Pointer(&buf[0])), C.size_t(len(buf)), &cErrno))
		if n < 0 {
			if syscall.Errno(cErrno) == syscall.EINTR {
				continue
			}
			return nil, syscall.Errno(cErrno)
		}

		if n == 0 {
			return nil, io.EOF
		}

		// Parse the buffer into filenames
		parseBuf := buf[:n]
		var count int
		for i := 0; i < len(parseBuf); i++ {
			if parseBuf[i] == 0 {
				count++
			}
		}

		names := make([]string, 0, count)
		start := 0
		for i := 0; i < len(parseBuf); i++ {
			if parseBuf[i] == 0 {
				names = append(names, string(parseBuf[start:i]))
				start = i + 1
			}
		}
		return names, nil
	}
}
