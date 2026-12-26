package main

import (
 "context"
 "encoding/json"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "path"
 "regexp"
 "strings"
 "time"
)

const hubBase="https://git.gtahub.st/"
const hubFailed="GTAHub check failed"
var hubName=regexp.MustCompile("^[A-Za-z0-9_][A-Za-z0-9_.-]{0,99}/[A-Za-z0-9_][A-Za-z0-9_.-]{0,99}$")
func hubRepo(raw string) string {
 if !strings.HasPrefix(raw,hubBase){return ""}
 s:=strings.TrimSuffix(strings.TrimPrefix(raw,hubBase),"/")
 s=strings.TrimSuffix(s,"/releases")
 s=strings.TrimSuffix(s,".git")
 if !hubName.MatchString(s)||strings.Contains(s,".."){return ""}
 return s
}
func hubLink(repo string)string{
 if repo==""||hubRepo(hubBase+repo)!=repo{return ""}
 return hubBase+repo+"/releases"
}
func rowURL(r Row)string{
 if r.Hub!="" && hubLink(r.Hub)!="" {return hubBase+r.Hub}
 return repositoryURL(r.Repo)
}
func hubSaved(cfg Settings,r Row)string{
 if !cfg.UseHub{return ""}
 return hubRepo(cfg.Mappings[strings.ToLower(cfg.Runner)+"|"+strings.ToLower(r.Rel)])
}
func hubCacheOK(cfg Settings,r Row,old Row)bool{
 saved:=hubSaved(cfg,r)
 if old.Hub!="" {return cfg.UseHub && (saved==old.Hub || (saved=="" && !old.HubManual && r.Repo==""))}
 return saved=="" && !(cfg.UseHub && old.Repo=="")
}

// Separate client: never use GitHub authentication, cookies or release asset URLs.
var hubClient=&http.Client{Timeout:5*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
func hubRead(ctx context.Context,endpoint string,out any)error{
 req,err:=http.NewRequestWithContext(ctx,http.MethodGet,hubBase+"api/v1/"+endpoint,nil)
 if err!=nil{return err}
 req.Header.Set("Accept","application/json")
 req.Header.Set("User-Agent","VItal/"+version)
 res,err:=hubClient.Do(req);if err!=nil{return err}
 defer res.Body.Close()
 if res.StatusCode!=200{return fmt.Errorf("GTAHub HTTP %d",res.StatusCode)}
 raw,err:=io.ReadAll(io.LimitReader(res.Body,(2<<20)+1))
 if err!=nil||len(raw)>2<<20{return fmt.Errorf("GTAHub response unavailable")}
 return json.Unmarshal(raw,out)
}
type hubProject struct{
 Full string `json:"full_name"`
 Fork,Mirror,Archived,Private bool
}
type hubSearch struct{Data []hubProject}
func hubCandidate(name string,results []hubProject)string{
 if len(results)>=20 || len(normalized(name))<4{return ""}
 found:=""
 for _,p:=range results{
 if p.Fork||p.Mirror||p.Archived||p.Private||hubLink(p.Full)==""||strings.HasPrefix(strings.ToLower(p.Full),"github/")||normalized(path.Base(p.Full))!=normalized(name){continue}
 if found!=""&&found!=p.Full{return ""}
 found=p.Full
 }
 return found
}
type hubFeed struct { releases []Release; err error }
type hubScan struct{
 start time.Time
 count int
 feeds map[string]hubFeed
 read func(context.Context,string,any)error
}
func (s *hubScan) get(ctx context.Context,endpoint string,out any)error{
 if s.start.IsZero(){s.start=time.Now()}
 if s.count>=24||time.Since(s.start)>40*time.Second{return fmt.Errorf("GTAHub check limit")}
 s.count++
 if s.read!=nil{return s.read(ctx,endpoint,out)}
 return hubRead(ctx,endpoint,out)
}
func (s *hubScan) feed(ctx context.Context,repo string)hubFeed{
 if s.feeds==nil{s.feeds=map[string]hubFeed{}}
 key:=strings.ToLower(repo)
 if f,ok:=s.feeds[key];ok{return f}
 var f hubFeed
 f.err=s.get(ctx,"repos/"+repo+"/releases?limit=50",&f.releases)
 s.feeds[key]=f
 return f
}
func hubLatest(rs []Release,pre bool)(best string,previewOnly bool){
 for _,v:=range rs{
 if v.Draft||len(v.Tag)>80{continue}
 parsed,ok:=parseVersion(v.Tag);if !ok{continue}
 if !pre&&(v.Prerelease||parsed.qualifier!=""){previewOnly=true;continue}
 if cmp,ok:=compareVersion(v.Tag,best);best==""||(ok&&cmp>0){best=v.Tag}
 }
 return best,previewOnly&&best==""
}
func (s *hubScan) check(ctx context.Context,root string,r Row,cfg Settings,repo string,manual,trusted bool)Row{
 if !cfg.UseHub||r.Kind!="mod"||ctx.Err()!=nil||hubLink(repo)==""{return r}
 f:=s.feed(ctx,repo)
 tag,preview:=hubLatest(f.releases,cfg.IncludePre)
 if !manual && (f.err!=nil || tag==""){return r}
 r.Repo="";r.DirectoryID="";r.Candidates=nil
 r.Hub=repo;r.HubManual=manual;r.Link=hubLink(repo)
 r.Source="GTAHub · "+repo
 r.Confirmed=trusted;r.Update=false;r.Latest="—"
 if manual{r.Installed=r.Meta;if r.Installed==""{r.Installed="Unknown"};r.Icon=nil;r.Evidence="";if r.Meta!=""{r.Evidence="Local file metadata"}}
 if f.err!=nil{r.Status=hubFailed;return r}
 if tag==""{r.Status="No published release";if preview{r.Status="Preview only / enable prereleases"};return r}
 r.Latest=tag
 if f,e:=target(root,r.Rel);e==nil{r.LocalHash,_=fileHash(f)}
 markStatus(&r,trusted)
 if !trusted {r.Update=false;r.Status="Review repository";if c,ok:=compareVersion(r.Installed,tag);ok&&c<0{r.Status="Possible update / review repo"}}
 if r.Evidence!=""{r.Evidence+=" | "}
 r.Evidence+="GTAHub release metadata"
 return r
}
func (b *checkBudget) checkSources(ctx context.Context,root string,r Row,entries []CatalogEntry,cfg Settings)Row{
 if saved:=hubSaved(cfg,r);saved!=""{return b.hub.check(ctx,root,r,cfg,saved,true,true)}
 result:=checkRow(ctx,root,r,entries,cfg,b)
 if !cfg.UseHub||result.Kind!="mod"||result.Repo!=""||result.Source==identityReviewSource||len(result.Candidates)>0||ctx.Err()!=nil{return result}
 matches:=directoryMatches(result,b.directory(ctx))
 if len(matches)>1{return result}
 if len(matches)==1 && matches[0].hub!=""{
 return b.hub.check(ctx,root,r,cfg,matches[0].hub,false,true).withFallback(result)
 }
 if result.DirectoryID==""&&result.Status!="Repository not found"{return result}
 name:=searchName(r.Rel)
 if len(normalized(name))<4||len(name)>80{return result}
 var list hubSearch
 if b.hub.get(ctx,"repos/search?limit=20&q="+url.QueryEscape(name),&list)!=nil{if result.DirectoryID==""{result.Status=hubFailed};return result}
 if repo:=hubCandidate(name,list.Data);repo!=""{if result.DirectoryID!=""{return b.hub.check(ctx,root,r,cfg,repo,false,false).withFallback(result)};return b.hub.check(ctx,root,result,cfg,repo,false,false)}
 return result
}
func(r Row)withFallback(old Row)Row{if r.Hub==""{return old};return r}
