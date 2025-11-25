# test-lib

ディレクトリ内の画像ファイルをリネームし、XMLファイル内のリンクを自動更新するGoライブラリです。

## 機能

- **画像ファイルの自動リネーム**: ディレクトリ内の画像ファイルを「ディレクトリ名-連番.拡張子」形式にリネーム
- **XMLリンクの自動更新**: リネームに伴い、XMLファイル内のファイル名参照を自動更新
- **プレビュー機能**: 実際にリネームする前に変更内容を確認可能
- **冪等性**: 既に正しい名前のファイルは変更しない

## サポートする画像形式

- JPEG (.jpg, .jpeg)
- PNG (.png)
- GIF (.gif)
- BMP (.bmp)
- TIFF (.tif, .tiff)
- WebP (.webp)

※大文字・小文字の拡張子に対応

## インストール

```bash
go get github.com/gozuk16/test/test-lib
```

## 使い方

### 基本的な使用例

```go
package main

import (
    "fmt"
    "log"

    "github.com/gozuk16/test/test-lib"
)

func main() {
    // ディレクトリ内の画像をリネーム
    err := renamer.RenameImagesInDirectory("/path/to/directory")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println("リネーム完了!")
}
```

### プレビュー機能の使用例

```go
package main

import (
    "fmt"
    "log"

    "github.com/gozuk16/test/test-lib"
)

func main() {
    // リネーム予定を確認(実際のリネームは行わない)
    results, err := renamer.GetRenamePreview("/path/to/directory")
    if err != nil {
        log.Fatal(err)
    }

    for _, result := range results {
        fmt.Printf("%s -> %s\n", result.OldName, result.NewName)
    }
}
```

## ディレクトリ構造の例

### リネーム前

```
my-photos/
├── IMG_001.jpg
├── photo.png
├── sunset.gif
└── index.xml
```

`index.xml` の内容:
```xml
<gallery>
    <image>IMG_001.jpg</image>
    <image>photo.png</image>
    <image>sunset.gif</image>
</gallery>
```

### リネーム後

```
my-photos/
├── my-photos-001.gif  (← sunset.gif)
├── my-photos-002.jpg  (← IMG_001.jpg)
├── my-photos-003.png  (← photo.png)
└── index.xml
```

`index.xml` の内容:
```xml
<gallery>
    <image>my-photos-002.jpg</image>
    <image>my-photos-003.png</image>
    <image>my-photos-001.gif</image>
</gallery>
```

※ファイルはアルファベット順にソートされてから連番が付与されます

## 開発

### テストの実行

```bash
# 全テストを実行
go test -v ./...

# カバレッジレポートを生成
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

### コードフォーマット

```bash
go fmt ./...
```

### 静的解析

```bash
go vet ./...
```

## ライセンス

MIT License

## 作者

gozuk16
with claude code assistant
