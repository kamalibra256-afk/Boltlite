package main

import (
	"os"
	"testing"
)

//Test1
func TestWALXrashTailRecovery(t *testing.T) {
	path :="crash_test.wal"
	_ = os.Remove(path)
	defer os.Remove(path)

	w, err := OpenWAL(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = w.Append("k1", "v1")
	w.Append("k2", "v2")
	_ = w.Close()

	//simulate power-cut crash mid-write
	f, _ := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0644)
	_, _ = f.Write([]byte{0x99, 0xaa, 0xbb, 0xcc, 0xdd})
	_ = f.Close()

	w2, _ := OpenWAL(path)
	defer w2.Close()

	got, err := w2.Recover()
	if err != nil {
		t.Fatalf("expected clean salvage of commited records after crash, got error: %v", err)
	}
	if got["k1"] != "v1" || got["k2"] != "v2" {
		t.Fatalf("expected k1-v1 and k2-v2, got %v", got)
	}

}

//Test 2:
func TestDeletedKeyReturnNotFound(t *testing.T) {
	path := "sst_del_test.db"
	defer os.Remove(path)

	mem := NewMemTable()
	mem.Put("user:9", "charlie")
	mem.Delete("user:9")
	_ = mem.Flush(path)

	val, found, err := ReadSSTable(path, "user:9")
	if err !=nil {
		t.Fatal(err)
	}
	if found || val != "" {
		t.Fatalf("expected deleted key to return found=faise, got val=%q found=%v", val, found)
	}
}

//Test3 
func TestCompactionNeverWins(t *testing.T){
	defer os.Remove("t_old.db")
	defer os.Remove("t_new.db")
	defer os.Remove("t_out.db")

	mOld := NewMemTable()
	mOld.Put("price", "100")
	_ = mOld.Flush("t_old.db")

	mNew := NewMemTable()
	mNew.Put("price", "250")
	_ = mNew.Flush("t_new.db")

	if err := CompactSStables("t_old.db", "t_new.db", "t_out.db"); err != nil {
		t.Fatal(err)
	}
	val, found, _ := ReadSSTable("t_out.db", "price")
	if !found || val != "250" {
		t.Fatalf("expected newer value '250', got val=%q found=%v", val, found)
	}
}