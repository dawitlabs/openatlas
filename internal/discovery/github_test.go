package discovery
import("context";"net/http";"net/http/httptest";"testing")
func TestPage(t *testing.T){
 s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 if r.URL.Query().Get("since")!="10"{t.Error("wrong cursor")}
 w.Write([]byte(`[{"id":11,"full_name":"a/b"}]`))
 }));defer s.Close()
 rows,err:=(Client{BaseURL:s.URL}).Page(context.Background(),10)
 if err!=nil||len(rows)!=1||rows[0].ID!=11{t.Fatalf("rows=%v err=%v",rows,err)}
}
func TestRateLimit(t *testing.T){
 s:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(429)}));defer s.Close()
 if _,err:=(Client{BaseURL:s.URL}).Page(context.Background(),0);err==nil{t.Fatal("expected error")}
}
