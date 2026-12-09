package sftpfs

import (
	"crypto/rand"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"
	"unicode/utf8"
)

// 임시 이름으로 쓰고, 다 쓰면 대상 이름으로 바꾸는 파일 쓰기 (spec/protocols.md §3 "파일 쓰기", D104).
// 전송이 중간에 끊기거나 취소돼도 대상 이름의 파일은 잘리지 않는다.
// 파일 올리기·받기·끌어 놓기 복사는 끊겼을 때 임시 파일을 남겨 이어 보낸다 (resume.go, D176).
// 이 파일의 writeReplace 는 이어 보내지 않는 쓰기(붙여넣기 이미지, 서버 → 서버 복사의 두 구간)에 쓴다.

// G_cszPartMark 는 쓰는 중인 임시 파일 이름의 표시다: "<대상 이름>.dtpart-<8자리 16진>".
const G_cszPartMark = ".dtpart-"

// G_ciPartStemMax 는 임시 이름에 넣는 대상 이름의 최대 바이트 수다 (파일 이름 한도 255 를 넘지 않게).
const G_ciPartStemMax = 200

// G_cmodeKeep 은 덮어쓸 때 기존 파일에서 그대로 옮기는 권한 비트다.
const G_cmodeKeep = fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky

// IsPartName 은 쓰는 중인 임시 파일 이름인지 본다.
func IsPartName(szName string) bool {
	iMark := len(szName) - len(G_cszPartMark) - 8
	if iMark <= 0 || szName[iMark:iMark+len(G_cszPartMark)] != G_cszPartMark {
		return false
	}
	for _, ch := range szName[iMark+len(G_cszPartMark):] {
		if !(ch >= '0' && ch <= '9') && !(ch >= 'a' && ch <= 'f') {
			return false
		}
	}
	return true
}

// partStem 은 임시 이름에 넣는 대상 이름이다 (길면 글자가 깨지지 않게 잘라 G_ciPartStemMax 바이트 이하로).
func partStem(be Backend, szPath string) string {
	szName := be.Base(szPath)
	for len(szName) > G_ciPartStemMax {
		_, nSize := utf8.DecodeLastRuneInString(szName)
		szName = szName[:len(szName)-nSize]
	}
	return szName
}

// partPath 는 szPath 와 같은 폴더의 임시 파일 경로를 만든다 (8자리는 무작위 — 이어 보내지 않는 쓰기용. 이어 보내는 전송은 resumePartPath).
func partPath(be Backend, szPath string) string {
	bRand := make([]byte, 4)
	_, _ = rand.Read(bRand)
	return be.Join(be.Dir(szPath), fmt.Sprintf("%s%s%x", partStem(be, szPath), G_cszPartMark, bRand))
}

// writeDirect 는 대상 이름을 바로 열어(없으면 만들고, 있으면 비우고) 쓴다. 중간에 끊기면 잘린 파일이 남는다.
func writeDirect(be Backend, szPath string, fnWrite func(w io.Writer) error) error {
	dst, errCreate := be.OpenWrite(szPath)
	if errCreate != nil {
		return errCreate
	}
	errWrite := fnWrite(dst)
	if errClose := dst.Close(); errWrite == nil {
		errWrite = errClose
	}
	return errWrite
}

// writeReplace 는 szPath 에 fnWrite 가 쓰는 내용을 넣는다. 같은 폴더의 임시 이름에 쓰고, 끝까지 쓴 뒤에만 szPath 로 바꾼다.
// fnWrite 가 실패하면(연결 끊김·취소 포함) 임시 파일을 지우고 szPath 는 건드리지 않는다.
//
// 다음 경우는 전처럼 szPath 에 바로 쓴다 (writeDirect):
//   - szPath 가 일반 파일이 아니다 (링크를 일반 파일로 바꾸지 않는다)
//   - 기존 파일에 소유자 쓰기 권한이 없다 (쓰기 금지 파일을 이름 바꾸기로 우회해 덮어쓰지 않는다)
//   - 임시 파일을 만들 수 없다 (폴더에 쓰기 권한이 없고 파일에만 있는 경우 등)
//   - 임시 파일의 소유자·그룹이 기존 파일과 다르거나 권한 비트를 맞출 수 없다 (소유자·권한을 바꾸지 않는다)
func writeReplace(be Backend, szPath string, fnWrite func(w io.Writer) error) error {
	infoOld, errOld := be.Lstat(szPath)
	bExists := errOld == nil
	if bExists && (!infoOld.Mode().IsRegular() || infoOld.Mode().Perm()&0o200 == 0) {
		return writeDirect(be, szPath, fnWrite)
	}
	szPart := partPath(be, szPath)
	dst, errCreate := be.OpenWrite(szPart)
	if errCreate != nil {
		return writeDirect(be, szPath, fnWrite)
	}
	if bExists && !matchOld(be, szPart, infoOld) {
		_ = dst.Close()
		_ = be.RemoveFile(szPart)
		return writeDirect(be, szPath, fnWrite)
	}
	errWrite := fnWrite(dst)
	if errClose := dst.Close(); errWrite == nil {
		errWrite = errClose
	}
	if errWrite != nil {
		_ = be.RemoveFile(szPart)
		return errWrite
	}
	if errSwap := replaceRetry(be, szPart, szPath); errSwap != nil {
		// 기존 파일이 사라진 채 실패했으면(덮어쓰는 이름 바꾸기가 없는 서버) 임시 파일이 하나 남은 사본이므로 지우지 않는다.
		// 그 이름을 오류에 실어 사용자가 찾을 수 있게 한다.
		// 원래 파일이 있는지 확인하지 못했으면(연결이 끊김 등) 사라졌을 수 있으므로 같은 것으로 본다 — 임시 파일을 지우면
		// 하나 남은 사본을 잃을 수 있다 (red team 재확인 2026-12-09).
		_, errNow := be.Lstat(szPath)
		if bExists && errNow != nil {
			return &PartLeftError{M_szPart: szPart, M_errCause: errSwap}
		}
		_ = be.RemoveFile(szPart)
		return errSwap
	}
	return nil
}

// PartLeftError 는 바꿔치기가 실패해 대상 이름의 파일은 사라지고 내용이 임시 파일에만 남았다는 뜻이다.
type PartLeftError struct {
	M_szPart   string // 내용이 남은 임시 파일의 경로
	M_errCause error
}

func (pErr *PartLeftError) Error() string {
	return fmt.Sprintf("content was left in %s: %v", pErr.M_szPart, pErr.M_errCause)
}

func (pErr *PartLeftError) Unwrap() error { return pErr.M_errCause }

// g_ciReplaceTries·g_durReplaceWait 는 이 PC 에서 바꿔치기가 실패했을 때 다시 해 보는 횟수와 간격이다.
// Windows 에서는 백신·색인 프로그램이 방금 쓴 파일을 잠깐 잡고 있어 이름 바꾸기가 한두 번 거절될 수 있다.
const (
	g_ciReplaceTries = 5
	g_durReplaceWait = 60 * time.Millisecond
)

// replaceRetry 는 임시 파일을 대상 이름으로 바꾼다. 이 PC 에서는 실패하면 잠깐씩 기다렸다 몇 번 더 해 본다.
func replaceRetry(be Backend, szPart string, szPath string) error {
	errSwap := be.Replace(szPart, szPath)
	if errSwap == nil || !be.IsLocal() {
		return errSwap
	}
	for iTry := 1; iTry < g_ciReplaceTries; iTry++ {
		if _, errPart := be.Lstat(szPart); errPart != nil {
			break // 임시 파일이 없으면 더 해 볼 것이 없다
		}
		time.Sleep(g_durReplaceWait)
		if errSwap = be.Replace(szPart, szPath); errSwap == nil {
			return nil
		}
	}
	return errSwap
}

// matchOld 는 방금 만든 임시 파일이 기존 파일의 소유자·그룹과 같은지 보고, 권한 비트를 기존 파일에 맞춘다.
// 내용을 쓰기 전에 부른다 (권한이 좁은 파일의 내용이 넓은 권한으로 잠시라도 놓이지 않게).
func matchOld(be Backend, szPart string, infoOld fs.FileInfo) bool {
	infoPart, errPart := be.Lstat(szPart)
	if errPart != nil {
		return false
	}
	szOwnerOld, szOwnerPart := be.OwnerKey(infoOld), be.OwnerKey(infoPart)
	if szOwnerOld != "" && szOwnerPart != "" && szOwnerOld != szOwnerPart {
		return false
	}
	modeOld := infoOld.Mode() & G_cmodeKeep
	if infoPart.Mode()&G_cmodeKeep == modeOld {
		return true
	}
	return be.Chmod(szPart, modeOld) == nil
}

// privateLocal 은 새 파일을 소유자 전용(0600)으로 만드는 이 PC 파일시스템이다 (서버에서 받은 파일).
type privateLocal struct{ LocalBackend }

func (privateLocal) OpenWrite(szPath string) (io.WriteCloser, error) {
	return os.OpenFile(szPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
}
