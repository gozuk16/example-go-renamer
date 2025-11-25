package renamer

import (
	"os"
	"path/filepath"
	"testing"
)

// テスト用のディレクトリとファイルを作成するヘルパー関数
func setupTestDir(t *testing.T, dirName string, files map[string]string) string {
	t.Helper()

	// 一時ディレクトリを作成
	tmpDir := t.TempDir()
	testDir := filepath.Join(tmpDir, dirName)
	if err := os.Mkdir(testDir, 0755); err != nil {
		t.Fatalf("テストディレクトリの作成に失敗: %v", err)
	}

	// ファイルを作成
	for filename, content := range files {
		filePath := filepath.Join(testDir, filename)
		if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
			t.Fatalf("テストファイルの作成に失敗 (%s): %v", filename, err)
		}
	}

	return testDir
}

// TestRenameImagesInDirectory_BasicRename は基本的なリネーム機能をテスト
func TestRenameImagesInDirectory_BasicRename(t *testing.T) {
	testDir := setupTestDir(t, "test-images", map[string]string{
		"image1.jpg": "dummy image content",
		"image2.png": "dummy image content",
		"image3.gif": "dummy image content",
		"data.xml":   `<root><image>image1.jpg</image><image>image2.png</image></root>`,
	})

	// リネーム実行
	if err := RenameImagesInDirectory(testDir); err != nil {
		t.Fatalf("RenameImagesInDirectory failed: %v", err)
	}

	// リネーム後のファイルが存在することを確認
	expectedFiles := []string{
		"test-images-001.jpg",
		"test-images-002.png",
		"test-images-003.gif",
		"data.xml",
	}

	for _, filename := range expectedFiles {
		filePath := filepath.Join(testDir, filename)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Errorf("期待されるファイルが存在しません: %s", filename)
		}
	}

	// XMLファイルの内容が更新されていることを確認
	xmlContent, err := os.ReadFile(filepath.Join(testDir, "data.xml"))
	if err != nil {
		t.Fatalf("XMLファイルの読み込みに失敗: %v", err)
	}

	expectedXML := `<root><image>test-images-001.jpg</image><image>test-images-002.png</image></root>`
	if string(xmlContent) != expectedXML {
		t.Errorf("XMLの内容が期待と異なります\n期待: %s\n実際: %s", expectedXML, string(xmlContent))
	}
}

// TestRenameImagesInDirectory_NoChange はリネーム不要な場合をテスト
func TestRenameImagesInDirectory_NoChange(t *testing.T) {
	testDir := setupTestDir(t, "test-dir", map[string]string{
		"test-dir-001.jpg": "dummy image content",
		"test-dir-002.png": "dummy image content",
		"data.xml":         `<root><image>test-dir-001.jpg</image></root>`,
	})

	// リネーム実行(変更なし)
	if err := RenameImagesInDirectory(testDir); err != nil {
		t.Fatalf("RenameImagesInDirectory failed: %v", err)
	}

	// ファイルが存在することを確認
	expectedFiles := []string{
		"test-dir-001.jpg",
		"test-dir-002.png",
		"data.xml",
	}

	for _, filename := range expectedFiles {
		filePath := filepath.Join(testDir, filename)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Errorf("ファイルが存在しません: %s", filename)
		}
	}

	// XMLファイルの内容が変更されていないことを確認
	xmlContent, err := os.ReadFile(filepath.Join(testDir, "data.xml"))
	if err != nil {
		t.Fatalf("XMLファイルの読み込みに失敗: %v", err)
	}

	expectedXML := `<root><image>test-dir-001.jpg</image></root>`
	if string(xmlContent) != expectedXML {
		t.Errorf("XMLの内容が変更されています\n期待: %s\n実際: %s", expectedXML, string(xmlContent))
	}
}

// TestRenameImagesInDirectory_MultipleXMLFiles は複数のXMLファイルをテスト
func TestRenameImagesInDirectory_MultipleXMLFiles(t *testing.T) {
	testDir := setupTestDir(t, "photos", map[string]string{
		"photo1.jpg": "dummy",
		"photo2.jpg": "dummy",
		"config.xml": `<config><file>photo1.jpg</file></config>`,
		"index.xml":  `<index><item>photo2.jpg</item></index>`,
	})

	// リネーム実行
	if err := RenameImagesInDirectory(testDir); err != nil {
		t.Fatalf("RenameImagesInDirectory failed: %v", err)
	}

	// 最初のXMLファイルを確認
	xmlContent1, err := os.ReadFile(filepath.Join(testDir, "config.xml"))
	if err != nil {
		t.Fatalf("XMLファイルの読み込みに失敗: %v", err)
	}
	expectedXML1 := `<config><file>photos-001.jpg</file></config>`
	if string(xmlContent1) != expectedXML1 {
		t.Errorf("config.xmlの内容が期待と異なります\n期待: %s\n実際: %s", expectedXML1, string(xmlContent1))
	}

	// 2番目のXMLファイルを確認
	xmlContent2, err := os.ReadFile(filepath.Join(testDir, "index.xml"))
	if err != nil {
		t.Fatalf("XMLファイルの読み込みに失敗: %v", err)
	}
	expectedXML2 := `<index><item>photos-002.jpg</item></index>`
	if string(xmlContent2) != expectedXML2 {
		t.Errorf("index.xmlの内容が期待と異なります\n期待: %s\n実際: %s", expectedXML2, string(xmlContent2))
	}
}

// TestRenameImagesInDirectory_NoImages は画像ファイルがない場合をテスト
func TestRenameImagesInDirectory_NoImages(t *testing.T) {
	testDir := setupTestDir(t, "empty-dir", map[string]string{
		"data.xml": `<root></root>`,
		"text.txt": "some text",
	})

	// リネーム実行(何も起きない)
	if err := RenameImagesInDirectory(testDir); err != nil {
		t.Fatalf("RenameImagesInDirectory failed: %v", err)
	}

	// ファイルが変更されていないことを確認
	xmlContent, err := os.ReadFile(filepath.Join(testDir, "data.xml"))
	if err != nil {
		t.Fatalf("XMLファイルの読み込みに失敗: %v", err)
	}

	expectedXML := `<root></root>`
	if string(xmlContent) != expectedXML {
		t.Errorf("XMLの内容が変更されています")
	}
}

// TestRenameImagesInDirectory_NoXML はXMLファイルがない場合をテスト
func TestRenameImagesInDirectory_NoXML(t *testing.T) {
	testDir := setupTestDir(t, "images-only", map[string]string{
		"photo1.jpg": "dummy",
		"photo2.png": "dummy",
	})

	// リネーム実行
	if err := RenameImagesInDirectory(testDir); err != nil {
		t.Fatalf("RenameImagesInDirectory failed: %v", err)
	}

	// リネーム後のファイルが存在することを確認
	expectedFiles := []string{
		"images-only-001.jpg",
		"images-only-002.png",
	}

	for _, filename := range expectedFiles {
		filePath := filepath.Join(testDir, filename)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Errorf("期待されるファイルが存在しません: %s", filename)
		}
	}
}

// TestRenameImagesInDirectory_InvalidPath は無効なパスをテスト
func TestRenameImagesInDirectory_InvalidPath(t *testing.T) {
	err := RenameImagesInDirectory("/non/existent/path")
	if err == nil {
		t.Error("存在しないパスでエラーが発生しませんでした")
	}
}

// TestRenameImagesInDirectory_NotDirectory はファイルパスを渡した場合をテスト
func TestRenameImagesInDirectory_NotDirectory(t *testing.T) {
	// 一時ファイルを作成
	tmpFile := filepath.Join(t.TempDir(), "test.txt")
	if err := os.WriteFile(tmpFile, []byte("test"), 0644); err != nil {
		t.Fatalf("テストファイルの作成に失敗: %v", err)
	}

	err := RenameImagesInDirectory(tmpFile)
	if err == nil {
		t.Error("ファイルパスでエラーが発生しませんでした")
	}
}

// TestGetRenamePreview はプレビュー機能をテスト
func TestGetRenamePreview(t *testing.T) {
	testDir := setupTestDir(t, "preview-test", map[string]string{
		"old1.jpg": "dummy",
		"old2.png": "dummy",
		"old3.gif": "dummy",
	})

	// プレビューを取得
	results, err := GetRenamePreview(testDir)
	if err != nil {
		t.Fatalf("GetRenamePreview failed: %v", err)
	}

	// 結果の数を確認
	if len(results) != 3 {
		t.Errorf("期待される結果数は3ですが、%d件でした", len(results))
	}

	// 期待される結果
	expected := []FileRenameResult{
		{OldName: "old1.jpg", NewName: "preview-test-001.jpg"},
		{OldName: "old2.png", NewName: "preview-test-002.png"},
		{OldName: "old3.gif", NewName: "preview-test-003.gif"},
	}

	for i, result := range results {
		if result.OldName != expected[i].OldName || result.NewName != expected[i].NewName {
			t.Errorf("結果[%d]が期待と異なります\n期待: %+v\n実際: %+v", i, expected[i], result)
		}
	}

	// 元のファイルが変更されていないことを確認
	if _, err := os.Stat(filepath.Join(testDir, "old1.jpg")); os.IsNotExist(err) {
		t.Error("プレビューで元のファイルが削除されました")
	}
}

// TestRenameImagesInDirectory_VariousExtensions は様々な拡張子をテスト
func TestRenameImagesInDirectory_VariousExtensions(t *testing.T) {
	testDir := setupTestDir(t, "ext-test", map[string]string{
		"image.JPG":  "dummy",
		"image.jpeg": "dummy",
		"image.PNG":  "dummy",
		"image.gif":  "dummy",
		"image.bmp":  "dummy",
		"image.webp": "dummy",
		"image.tiff": "dummy",
		"data.xml":   `<root></root>`,
	})

	// リネーム実行
	if err := RenameImagesInDirectory(testDir); err != nil {
		t.Fatalf("RenameImagesInDirectory failed: %v", err)
	}

	// 7つの画像ファイルがリネームされることを確認
	expectedCount := 7
	entries, err := os.ReadDir(testDir)
	if err != nil {
		t.Fatalf("ディレクトリの読み込みに失敗: %v", err)
	}

	imageCount := 0
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) != ".xml" {
			imageCount++
		}
	}

	if imageCount != expectedCount {
		t.Errorf("リネームされた画像ファイル数が期待と異なります。期待: %d, 実際: %d", expectedCount, imageCount)
	}
}

// TestRenameImagesInDirectory_SortOrder はソート順序をテスト
func TestRenameImagesInDirectory_SortOrder(t *testing.T) {
	testDir := setupTestDir(t, "sort-test", map[string]string{
		"zebra.jpg":  "dummy",
		"apple.jpg":  "dummy",
		"banana.jpg": "dummy",
		"data.xml":   `<root></root>`,
	})

	// リネーム実行
	if err := RenameImagesInDirectory(testDir); err != nil {
		t.Fatalf("RenameImagesInDirectory failed: %v", err)
	}

	// アルファベット順にリネームされることを確認
	// apple.jpg -> sort-test-001.jpg
	// banana.jpg -> sort-test-002.jpg
	// zebra.jpg -> sort-test-003.jpg
	expectedFiles := []string{
		"sort-test-001.jpg", // apple.jpg
		"sort-test-002.jpg", // banana.jpg
		"sort-test-003.jpg", // zebra.jpg
	}

	for _, filename := range expectedFiles {
		filePath := filepath.Join(testDir, filename)
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			t.Errorf("期待されるファイルが存在しません: %s", filename)
		}
	}
}
