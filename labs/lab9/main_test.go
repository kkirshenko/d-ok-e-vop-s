package main

import "testing"

func TestIsPalindrome(t *testing.T) {
 tests:=[]struct{name,word string; want bool}{
  {"simple","level",true},{"case insensitive","Level",true},
  {"unicode","А роза упала на лапу Азора",true},
  {"not palindrome","docker",false},{"empty","   ",false},
 }
 for _,tt:=range tests { t.Run(tt.name,func(t *testing.T) {
  if got:=isPalindrome(tt.word); got!=tt.want { t.Fatalf("isPalindrome(%q)=%v, want %v",tt.word,got,tt.want) }
 }) }
}
