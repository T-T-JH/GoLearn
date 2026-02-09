package main

import "testing"

func TestHello (t *testing.T){
    assertCorrectMessage := func (t *testing.T , got string , want  string){
        t.Helper()
        if got != want {
            t.Errorf ("got %q want %q" , got , want)
        }
    }

    t.Run("says hello to people", func(t *testing.T){
        got := Hello("Alice" , "")
        want := "Hello, Alice"
        assertCorrectMessage (t , got , want)
    })

    t.Run("It's an empty string" , func(t *testing.T){
        got := Hello("" , "")
        want := "Hello, World"
        assertCorrectMessage (t , got , want)
    })
}

