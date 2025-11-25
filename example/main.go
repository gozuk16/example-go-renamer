package main

import (
	"fmt"
	"log"

	"github.com/gozuk16/test/test-lib"
)

func main() {
	// 使用例1: プレビュー機能
	fmt.Println("=== リネームプレビュー ===")
	results, err := renamer.GetRenamePreview("./sample-dir")
	if err != nil {
		log.Printf("プレビュー取得エラー: %v", err)
	} else {
		for _, result := range results {
			fmt.Printf("%s -> %s\n", result.OldName, result.NewName)
		}
	}

	// 使用例2: 実際のリネーム
	fmt.Println("\n=== 実際のリネーム実行 ===")
	err = renamer.RenameImagesInDirectory("./sample-dir")
	if err != nil {
		log.Printf("リネームエラー: %v", err)
	} else {
		fmt.Println("リネーム完了!")
	}
}
