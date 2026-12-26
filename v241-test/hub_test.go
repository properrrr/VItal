package main
import("context";"testing";"encoding/json";"strings";"time";"os")
func TestHubGuard(t *testing.T){
 for _,s:=range []string{"https://git.gtahub.st.evil/dev/mod","http://git.gtahub.st/dev/mod",hubBase+"dev/mod?x",hubBase+"dev/../mod",hubBase+"dev/mod%2freleases",hubBase+"dev/mod/releases/tag/v2"}{if hubRepo(s)!=""{t.Fatal(s)}}
 if hubRepo(hubBase+"dev/mod/releases")!="dev/mod"{t.Fatal("URL")}
 p:=[]hubProject{{Full:"dev/HomeStead"},{Full:"mirror/HomeStead",Mirror:true}}
 if hubCandidate("homestead",p)!="dev/HomeStead"||hubCandidate("homestead",append(p,hubProject{Full:"other/homestead"}))!=""{t.Fatal("discovery")}
}
func TestHubRelease(t *testing.T){
 b:=checkBudget{}
 b.hub.read=func(ctx context.Context,ep string,out any)error{
 if ep!="repos/dev/homestead/releases?limit=50"{t.Fatal(ep)}
 return json.Unmarshal([]byte(`[{"tag_name":"v9.0","draft":true},{"tag_name":"v1.9"},{"tag_name":"v1.10"},{"tag_name":"v2.0","prerelease":true},{"tag_name":"v3.0-beta.1"}]`),out)
 }
 r:=Row{Kind:"mod",Rel:"mods/homestead.dll",Installed:"1.9",Meta:"1.9"}
 cfg:=Settings{Runner:"A",Mappings:map[string]string{"a|mods/homestead.dll":hubBase+"dev/homestead"}}
 ctx:=context.Background();root:=t.TempDir()
 if hubSaved(cfg,r)!=""{t.Fatal("disabled")}
 cfg.UseHub=true
 got:=b.checkSources(ctx,root,r,nil,cfg)
 if !got.Update||got.Latest!="v1.10"||!safeCacheResult(got)||!got.HubManual{t.Fatal(got)}
 got.Link="https://example.org";if safeCacheResult(got){t.Fatal("unsafe")}
 cfg.IncludePre=true
 got=b.checkSources(ctx,root,r,nil,cfg)
 if got.Latest!="v3.0-beta.1"||b.hub.count!=1{t.Fatal(got)}
 cfg.UseHub=false
 if hubCacheOK(cfg,r,got){t.Fatal("stale")}
 cfg.UseHub=true
 got=b.hub.check(ctx,root,r,cfg,"dev/homestead",false,false)
 if got.Update||got.Confirmed{t.Fatal("unverified match")}
}
func TestHubDirectory(t *testing.T){
 entries:=parseDirectory([]byte(strings.ReplaceAll(directoryFixture,"https://unsupported.example/","https://git.gtahub.st/")))
 if entries[0].hub!="seven/homestead"{t.Fatal(entries)}
 b:=checkBudget{directoryLoaded:true,directoryEntries:entries}
 b.hub.read=func(ctx context.Context,ep string,out any)error{return json.Unmarshal([]byte(`[{"tag_name":"v1.2.0"}]`),out)}
 r:=Row{Rel:"mods/homestead.dll",Kind:"mod",Installed:"1.1.0"}
 got:=b.checkSources(context.Background(),t.TempDir(),r,nil,Settings{UseHub:true})
 if got.Hub!="seven/homestead"||!got.Update||got.Latest!="v1.2.0"{t.Fatal(got)}
}
func TestHubPublic(t *testing.T){
 if os.Getenv("VITAL_HUB_SMOKE")==""{t.Skip("optional")}
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
 var list hubSearch
 if e:=hubRead(ctx,"repos/search?limit=20&q=homestead",&list);e!=nil{t.Skip(e)}
 name:=hubCandidate("homestead",list.Data);t.Log("public search",len(list.Data),name)
 if name=="" {t.Skip("no unique match")}
 var rs []Release
 if e:=hubRead(ctx,"repos/"+name+"/releases?limit=50",&rs);e!=nil{t.Skip(e)}
 latest,_:=hubLatest(rs,true);t.Log("release count",len(rs),"latest",latest)
}
