package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
)

const saveFile = "public/memo.txt" // データファイルの保存先

func generateCSRFToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.StdEncoding.EncodeToString(b)
}

func main() {
	fmt.Println("Week 12 課題")
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

// セッションごとにトークンを生成

func memo(w http.ResponseWriter, r *http.Request) {
	// トークン生成
	token := generateCSRFToken()
	http.SetCookie(w, &http.Cookie{
		Name:     "csrf_token",
		Value:    token,
		HttpOnly: true,
		Path:     "/",
	})
	// データファイルを開く
	text, err := os.ReadFile(saveFile)
	if err != nil {
		text = []byte("ここにメモを記入してください。")
	}
	// HTMLのフォームを返す
	htmlText := html.EscapeString(string(text))
	s := "<html>" +
		"<style>textarea { width:99%; height:200px; }</style>" +
		"<form method='post' action='/mwrite'>" +
		"<textarea name='text'>" + htmlText + "</textarea>" +
		"<input type='hidden' name='csrf_token' value='" + token + "'>" +
		"<input type='submit' value='保存' /></form></html>"
	w.Write([]byte(s))
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POSTメソッドでアクセスしてください。", http.StatusMethodNotAllowed)
		return
	}
	// 投稿されたフォームを解析
	r.ParseForm()
	if len(r.Form["text"]) == 0 { // 値が書き込まれてない時
		w.Write([]byte("フォームから投稿してください。"))
		return
	}
	formToken := r.Form.Get("csrf_token")
	cookie, err := r.Cookie("csrf_token")
	if err != nil || cookie.Value != formToken {
		http.Error(w, "CSRFトークンが不正です", http.StatusForbidden)
		return
	}
	r.ParseForm()
	text := r.Form["text"][0]
	if err := os.WriteFile(saveFile, []byte(text), 0644); err != nil {
		http.Error(w, "保存に失敗しました", http.StatusInternalServerError)
		return
	}
	// データファイルへ書き込む
	fmt.Println("save: " + text)
	// ルートページへリダイレクトして戻る --- (*4)
	http.Redirect(w, r, "/memo", 303)
}
