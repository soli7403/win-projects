//go:build darwin

// Package clipboard 는 macOS 클립보드(NSPasteboard)의 텍스트·파일 목록·이미지를 읽고 쓴다
// (spec/protocols.md §3 클립보드 세부, D201). Windows 판과 같은 함수를 같은 뜻으로 제공한다.
package clipboard

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#include <stdlib.h>
#include <string.h>
#include <limits.h>
#import <AppKit/AppKit.h>

// dtCopyBytes 는 NSData 를 malloc 한 버퍼로 복사한다 (Go 가 free 한다). 비었으면 NULL.
static void *dtCopyBytes(NSData *pData, int *piLen) {
	*piLen = 0;
	if (pData == nil || pData.length == 0 || pData.length > INT_MAX) {
		return NULL; // 2GB 를 넘는 값은 길이(int)가 넘치므로 받지 않는다
	}
	void *pBuf = malloc(pData.length);
	if (pBuf == NULL) {
		return NULL;
	}
	memcpy(pBuf, pData.bytes, pData.length);
	*piLen = (int)pData.length;
	return pBuf;
}

// dtClipReadText 는 클립보드 글자를 UTF-8 로 돌려준다. 없으면 NULL.
static void *dtClipReadText(int *piLen) {
	@autoreleasepool {
		NSString *szText = [[NSPasteboard generalPasteboard] stringForType:NSPasteboardTypeString];
		if (szText == nil) {
			*piLen = 0;
			return NULL;
		}
		return dtCopyBytes([szText dataUsingEncoding:NSUTF8StringEncoding], piLen);
	}
}

// dtClipWriteText 는 UTF-8 글자를 클립보드에 쓴다. 성공하면 1.
static int dtClipWriteText(const char *pText, int iLen) {
	@autoreleasepool {
		NSString *szText = [[NSString alloc] initWithBytes:pText length:(NSUInteger)iLen encoding:NSUTF8StringEncoding];
		if (szText == nil) {
			return 0;
		}
		NSPasteboard *pBoard = [NSPasteboard generalPasteboard];
		[pBoard clearContents];
		return [pBoard setString:szText forType:NSPasteboardTypeString] ? 1 : 0;
	}
}

// dtClipFiles 는 파인더에서 복사한 파일 경로들을 NUL 로 이어 돌려준다. 없으면 NULL.
static void *dtClipFiles(int *piLen) {
	@autoreleasepool {
		NSArray *arrUrls = [[NSPasteboard generalPasteboard] readObjectsForClasses:@[ [NSURL class] ]
			options:@{ NSPasteboardURLReadingFileURLsOnlyKey : @YES }];
		NSMutableData *pOut = [NSMutableData data];
		for (NSURL *pUrl in arrUrls) {
			const char *pPath = pUrl.fileSystemRepresentation;
			if (pPath == NULL) {
				continue;
			}
			[pOut appendBytes:pPath length:strlen(pPath) + 1];
		}
		return dtCopyBytes(pOut, piLen);
	}
}

// dtClipImageData 는 클립보드 이미지를 PNG 로 돌려준다. 없으면 NULL.
static NSData *dtClipImageData(void) {
	NSPasteboard *pBoard = [NSPasteboard generalPasteboard];
	NSData *pPng = [pBoard dataForType:NSPasteboardTypePNG];
	if (pPng != nil) {
		return pPng;
	}
	NSData *pTiff = [pBoard dataForType:NSPasteboardTypeTIFF];
	if (pTiff == nil) {
		NSArray *arrImages = [pBoard readObjectsForClasses:@[ [NSImage class] ] options:nil];
		if (arrImages.count > 0) {
			pTiff = [(NSImage *)arrImages[0] TIFFRepresentation];
		}
	}
	if (pTiff == nil) {
		return nil;
	}
	NSBitmapImageRep *pRep = [NSBitmapImageRep imageRepWithData:pTiff];
	if (pRep == nil) {
		return nil;
	}
	return [pRep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
}

// dtClipHasImage 는 클립보드에 이미지 형식이 있으면 1.
static int dtClipHasImage(void) {
	@autoreleasepool {
		NSPasteboard *pBoard = [NSPasteboard generalPasteboard];
		NSString *szFound = [pBoard availableTypeFromArray:@[ NSPasteboardTypePNG, NSPasteboardTypeTIFF ]];
		return szFound != nil ? 1 : 0;
	}
}

// dtClipImagePNG 는 클립보드 이미지를 PNG 바이트로 돌려준다. 없으면 NULL.
static void *dtClipImagePNG(int *piLen) {
	@autoreleasepool {
		return dtCopyBytes(dtClipImageData(), piLen);
	}
}
*/
import "C"

import (
	"bytes"
	"dariterm/internal/i18n"
	"os"
	"strings"
	"sync"
	"unsafe"
)

// g_mtxPasteboard 는 클립보드 호출을 하나씩 줄 세운다 (AppKit 이 NSPasteboard 의 동시 사용을 보장하지 않는다 — Windows 판의 열기·닫기와 같은 구실).
var g_mtxPasteboard sync.Mutex

// ErrNoImage 는 클립보드에 이미지가 없을 때의 오류다.
var ErrNoImage = i18n.NewError("be.clip.noImage")

// errWrite 는 클립보드에 쓰지 못했을 때의 오류다.
var errWrite = i18n.NewError("be.clip.write")

// takeBytes 는 C 가 malloc 한 버퍼를 Go 바이트로 옮기고 버퍼를 놓는다.
func takeBytes(pBuf unsafe.Pointer, iLen C.int) []byte {
	if pBuf == nil {
		return nil
	}
	defer C.free(pBuf)
	return C.GoBytes(pBuf, iLen)
}

// ReadText 는 클립보드 글자를 읽는다. 없으면 빈 문자열.
func ReadText() (string, error) {
	g_mtxPasteboard.Lock()
	defer g_mtxPasteboard.Unlock()
	var iLen C.int
	return string(takeBytes(C.dtClipReadText(&iLen), iLen)), nil
}

// WriteText 는 글자를 클립보드에 쓴다.
func WriteText(szText string) error {
	g_mtxPasteboard.Lock()
	defer g_mtxPasteboard.Unlock()
	// 잘못된 UTF-8 은 U+FFFD 로 바꾼다 (Windows 판처럼 쓰기가 실패하지 않게).
	szText = strings.ToValidUTF8(szText, "\uFFFD")
	pText := C.CBytes([]byte(szText + "\x00"))
	defer C.free(pText)
	if C.dtClipWriteText((*C.char)(pText), C.int(len(szText))) == 0 {
		return errWrite
	}
	return nil
}

// HasImage 는 클립보드에 이미지(PNG·TIFF)가 있는지 본다.
func HasImage() bool {
	g_mtxPasteboard.Lock()
	defer g_mtxPasteboard.Unlock()
	return C.dtClipHasImage() == 1
}

// Files 는 파인더에서 복사한 파일 목록 중 디스크에 실제로 있는 것만 돌려준다.
func Files() ([]string, error) {
	g_mtxPasteboard.Lock()
	var iLen C.int
	bAll := takeBytes(C.dtClipFiles(&iLen), iLen)
	g_mtxPasteboard.Unlock()
	slFiles := []string{}
	for _, bPath := range bytes.Split(bAll, []byte{0}) {
		if len(bPath) == 0 {
			continue
		}
		szPath := string(bPath)
		if _, errStat := os.Stat(szPath); errStat == nil {
			slFiles = append(slFiles, szPath)
		}
	}
	return slFiles, nil
}

// ImagePNG 는 클립보드 이미지를 PNG 바이트로 돌려준다 (TIFF 만 있으면 PNG 로 바꾼다).
func ImagePNG() ([]byte, error) {
	g_mtxPasteboard.Lock()
	var iLen C.int
	bPng := takeBytes(C.dtClipImagePNG(&iLen), iLen)
	g_mtxPasteboard.Unlock()
	if len(bPng) == 0 {
		return nil, ErrNoImage
	}
	return bPng, nil
}
