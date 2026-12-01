package discovery
import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "time"
)
type Repository struct {
 ID int64 `json:"id"`
 FullName string `json:"full_name"`
 Description *string `json:"description"`
 URL string `json:"html_url"`
 Fork bool `json:"fork"`
}
type Client struct {HTTP *http.Client;Token string; BaseURL string}
func(c Client) Page(ctx context.Context,since int64)([]Repository,error){
 base:=c.BaseURL;if base==""{base="https://api.github.com"}
 req,err:=http.NewRequestWithContext(ctx,"GET",fmt.Sprintf("%s/repositories?since=%d",base,since),nil);if err!=nil{return nil,err}
 req.Header.Set("Accept","application/vnd.github+json")
 req.Header.Set("X-GitHub-Api-Version","2022-11-28")
 req.Header.Set("User-Agent","OpenAtlas")
 if c.Token!=""{req.Header.Set("Authorization","Bearer "+c.Token)}
 h:=c.HTTP;if h==nil{h=&http.Client{Timeout:30*time.Second}}
 res,err:=h.Do(req);if err!=nil{return nil,err};defer res.Body.Close()
 if res.StatusCode!=200{return nil,fmt.Errorf("GitHub HTTP %d; retry-after=%s; rate-reset=%s; stop and resume later",res.StatusCode,res.Header.Get("Retry-After"),res.Header.Get("X-RateLimit-Reset"))}
 var rows []Repository
 if err:=json.NewDecoder(io.LimitReader(res.Body,16<<20)).Decode(&rows);err!=nil{return nil,err}
 for _,r:=range rows{if r.ID<=since{return nil,fmt.Errorf("non-increasing repository ID")};since=r.ID}
 return rows,nil
}
