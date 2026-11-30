package main

import (
 "encoding/json"
 "flag"
 "log"
 "net/http"
 "os"
 "strings"
 "unicode"
)

func isPalindrome(value string) bool {
 var runes []rune
 for _, r := range strings.ToLower(value) {
  if unicode.IsLetter(r) || unicode.IsNumber(r) { runes = append(runes, r) }
 }
 if len(runes)==0 { return false }
 for l,r:=0,len(runes)-1; l<r; l,r=l+1,r-1 { if runes[l]!=runes[r] { return false } }
 return true
}

func checkHandler(w http.ResponseWriter,r *http.Request) {
 if r.Method!=http.MethodGet { http.Error(w,"method not allowed",http.StatusMethodNotAllowed); return }
 word:=r.URL.Query().Get("word")
 if strings.TrimSpace(word)=="" { http.Error(w,"query parameter 'word' is required",http.StatusBadRequest); return }
 w.Header().Set("Content-Type","application/json; charset=utf-8")
 _=json.NewEncoder(w).Encode(map[string]bool{"palindrome":isPalindrome(word)})
}

func main() {
 healthcheck:=flag.Bool("healthcheck",false,"check local HTTP health endpoint")
 flag.Parse()
 if *healthcheck {
  resp,err:=http.Get("http://127.0.0.1:8080/healthz")
  if err!=nil { os.Exit(1) }
  _=resp.Body.Close()
  if resp.StatusCode!=http.StatusOK { os.Exit(1) }
  return
 }
 mux:=http.NewServeMux()
 mux.HandleFunc("/check",checkHandler)
 mux.HandleFunc("/healthz",func(w http.ResponseWriter,r *http.Request) {
  if r.Method!=http.MethodGet { http.Error(w,"method not allowed",http.StatusMethodNotAllowed); return }
  w.WriteHeader(http.StatusOK); _,_=w.Write([]byte("ok\n"))
 })
 log.Println("palindrome service listening on :8080")
 log.Fatal(http.ListenAndServe(":8080",mux))
}
