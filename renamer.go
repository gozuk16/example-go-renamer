package renamer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// 画像ファイルの拡張子リスト
var imageExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".bmp":  true,
	".tif":  true,
	".tiff": true,
	".webp": true,
}

// FileRenameResult はリネーム結果を保持する構造体
type FileRenameResult struct {
	OldName string
	NewName string
}

// RenameImagesInDirectory はディレクトリ内の画像ファイルをリネームし、
// XMLファイル内のリンクを更新する
func RenameImagesInDirectory(dirPath string) error {
	// ディレクトリの存在確認
	info, err := os.Stat(dirPath)
	if err != nil {
		return fmt.Errorf("ディレクトリの確認に失敗: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("指定されたパスはディレクトリではありません: %s", dirPath)
	}

	// ディレクトリ名を取得
	dirName := filepath.Base(dirPath)

	// ファイル一覧を取得
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("ディレクトリの読み込みに失敗: %w", err)
	}

	// 画像ファイルとXMLファイルを分類
	var imageFiles []string
	var xmlFiles []string

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		filename := entry.Name()
		ext := strings.ToLower(filepath.Ext(filename))

		if imageExtensions[ext] {
			imageFiles = append(imageFiles, filename)
		} else if ext == ".xml" {
			xmlFiles = append(xmlFiles, filename)
		}
	}

	// 画像ファイルをソート(安定したリネームのため)
	sort.Strings(imageFiles)

	// リネーム計画を作成
	renameMap := make(map[string]string)
	for i, oldName := range imageFiles {
		ext := filepath.Ext(oldName)
		newName := fmt.Sprintf("%s-%03d%s", dirName, i+1, ext)

		// 元のファイル名と同じ場合はスキップ
		if oldName != newName {
			renameMap[oldName] = newName
		}
	}

	// リネームが必要ない場合は早期リターン
	if len(renameMap) == 0 {
		return nil
	}

	// 実際にファイルをリネーム
	for oldName, newName := range renameMap {
		oldPath := filepath.Join(dirPath, oldName)
		newPath := filepath.Join(dirPath, newName)

		if err := os.Rename(oldPath, newPath); err != nil {
			return fmt.Errorf("ファイルのリネームに失敗 (%s -> %s): %w", oldName, newName, err)
		}
	}

	// XMLファイル内のリンクを更新
	for _, xmlFile := range xmlFiles {
		xmlPath := filepath.Join(dirPath, xmlFile)
		if err := updateXMLLinks(xmlPath, renameMap); err != nil {
			return fmt.Errorf("XMLファイルの更新に失敗 (%s): %w", xmlFile, err)
		}
	}

	return nil
}

// updateXMLLinks はXMLファイル内の画像ファイル名を更新する
func updateXMLLinks(xmlPath string, renameMap map[string]string) error {
	// XMLファイルを読み込み
	content, err := os.ReadFile(xmlPath)
	if err != nil {
		return fmt.Errorf("XMLファイルの読み込みに失敗: %w", err)
	}

	// 元のコンテンツを保持
	originalContent := content

	// 各ファイル名を置換
	for oldName, newName := range renameMap {
		content = bytes.ReplaceAll(content, []byte(oldName), []byte(newName))
	}

	// 変更がない場合は書き込まない
	if bytes.Equal(originalContent, content) {
		return nil
	}

	// XMLファイルを書き込み
	if err := os.WriteFile(xmlPath, content, 0644); err != nil {
		return fmt.Errorf("XMLファイルの書き込みに失敗: %w", err)
	}

	return nil
}

// GetRenamePreview はリネーム予定の一覧を取得する(実際のリネームは行わない)
func GetRenamePreview(dirPath string) ([]FileRenameResult, error) {
	// ディレクトリの存在確認
	info, err := os.Stat(dirPath)
	if err != nil {
		return nil, fmt.Errorf("ディレクトリの確認に失敗: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("指定されたパスはディレクトリではありません: %s", dirPath)
	}

	// ディレクトリ名を取得
	dirName := filepath.Base(dirPath)

	// ファイル一覧を取得
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("ディレクトリの読み込みに失敗: %w", err)
	}

	// 画像ファイルを抽出
	var imageFiles []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		filename := entry.Name()
		ext := strings.ToLower(filepath.Ext(filename))

		if imageExtensions[ext] {
			imageFiles = append(imageFiles, filename)
		}
	}

	// 画像ファイルをソート
	sort.Strings(imageFiles)

	// リネーム予定を作成
	var results []FileRenameResult
	for i, oldName := range imageFiles {
		ext := filepath.Ext(oldName)
		newName := fmt.Sprintf("%s-%03d%s", dirName, i+1, ext)

		results = append(results, FileRenameResult{
			OldName: oldName,
			NewName: newName,
		})
	}

	return results, nil
}
