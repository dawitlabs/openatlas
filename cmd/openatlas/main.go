package main

import (
 "context"
 "encoding/json"
 "flag"
 "fmt"
 "net/http"
 "os"
 "os/signal"
 "path/filepath"
 "time"
 "github.com/dawitlabs/openatlas/internal/discovery"
)

func run() error {
 limit := flag.Int("pages", 10, "maximum pages per run")
 dir := flag.String("data", "data", "output directory")
 flag.Parse()
 if *limit < 1 { return fmt.Errorf("pages must be positive") }
 if err := os.MkdirAll(*dir, 0700); err != nil { return err }
 ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
 defer stop()
 client := discovery.Client{HTTP: &http.Client{Timeout: 30*time.Second}, Token: os.Getenv("GITHUB_TOKEN")}
 var cursor int64
 // Each completed page is its own atomic checkpoint. Resume from the highest page filename.
 entries, err := os.ReadDir(*dir); if err != nil { return err }
 for _, e := range entries { var id int64; if n,_ := fmt.Sscanf(e.Name(),"page-%d.json",&id); n==1 && e.Name()==fmt.Sprintf("page-%020d.json",id) && id>cursor {cursor=id} }
 for i:=0;i<*limit;i++ {
  rows, err := client.Page(ctx,cursor); if err != nil {return err}
  if len(rows)==0 {break}
  next:=rows[len(rows)-1].ID
  if next<=cursor {return fmt.Errorf("cursor did not advance")}
  b,err:=json.Marshal(rows); if err!=nil{return err}
  f,err:=os.CreateTemp(*dir,".page-");if err!=nil{return err}
  name:=f.Name()
  _,err=f.Write(b);if err==nil{err=f.Sync()}; closeErr:=f.Close();if err==nil{err=closeErr}
  if err==nil{err=os.Rename(name,filepath.Join(*dir,fmt.Sprintf("page-%020d.json",next)))}
  if err!=nil{os.Remove(name);return err}
  cursor=next
  fmt.Printf("stored %d records; cursor=%d\n",len(rows),cursor)
  select {case <-ctx.Done():return ctx.Err();case <-time.After(time.Second):}
 }
 return nil
}
func main(){if err:=run();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
