# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- 画像ファイルリネーム機能を実装
  - ディレクトリ内の画像ファイルを「ディレクトリ名-連番.拡張子」形式にリネーム
  - サポートする画像形式: jpg, jpeg, png, gif, bmp, tif, tiff, webp
  - 大文字・小文字の拡張子に対応
- XMLファイル内のファイル名参照を自動更新
  - 画像ファイルのリネームに伴い、XMLファイル内のリンクを自動更新
  - 複数のXMLファイルに対応
- リネームプレビュー機能を実装
  - 実際にリネームせずに変更予定を確認できる機能
- 包括的なテストスイートを実装
  - 正常系・異常系・エッジケースを網羅
  - テストカバレッジレポート生成機能
- Makefileを追加
  - test, build, lint, coverage などの開発タスクを自動化
- TODO.mdを追加
  - 開発タスクの管理と進捗追跡

### Technical Details
- パッケージ名: `github.com/gozuk16/test/test-lib`
- Go バージョン: 1.21以上
- 外部依存なし(標準ライブラリのみ使用)

### Design Decisions
- ファイル名の衝突を避けるため、ソート順に連番を付与
- 変更がない場合はファイル操作をスキップ(冪等性の保証)
- エラーハンドリングを明示的に実装
