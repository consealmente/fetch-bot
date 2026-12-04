package main

import (
 "archive/zip"
 "crypto/sha256"
 "embed"
 "encoding/hex"
 "fmt"
 "io"
 "io/fs"
 "net/http"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "time"
)

//go:embed app/*
var application embed.FS
const version = "45.6.1"
const appVersion = "3.0.0"
var client = &http.Client{Timeout: 15*time.Minute}
func get(url string)(*http.Response,error){r,e:=client.Get(url);if e!=nil{return nil,e};if r.StatusCode!=200{r.Body.Close();return nil,fmt.Errorf("download HTTP %d: %s",r.StatusCode,url)};return r,nil}
func checksum(url,name string)(string,error){r,e:=get(url);if e!=nil{return "",e};defer r.Body.Close();b,e:=io.ReadAll(io.LimitReader(r.Body,2<<20));if e!=nil{return "",e};for _,l:=range strings.Split(string(b),"\n"){p:=strings.Fields(l);if len(p)==2&&strings.TrimPrefix(p[1],"*")==name&&len(p[0])==64{if _,e:=hex.DecodeString(p[0]);e==nil{return strings.ToLower(p[0]),nil}}};return "",fmt.Errorf("official checksum missing for %s",name)}
type progress struct{total,read,next int64}
func(p *progress)Write(b []byte)(int,error){p.read+=int64(len(b));if p.read>=p.next{if p.total>0{fmt.Printf("\rDownloading Electron: %d%% (%d MB)",p.read*100/p.total,p.read/(1024*1024))}else{fmt.Printf("\rDownloading Electron: %d MB",p.read/(1024*1024))};p.next=p.read+4*1024*1024};return len(b),nil}
func download(url,dest,want string)error{r,e:=get(url);if e!=nil{return e};defer r.Body.Close();f,e:=os.Create(dest);if e!=nil{return e};h:=sha256.New();p:=&progress{total:r.ContentLength};_,e=io.Copy(io.MultiWriter(f,h,p),io.LimitReader(r.Body,1<<30));ce:=f.Close();fmt.Println();if e!=nil{return e};if ce!=nil{return ce};if hex.EncodeToString(h.Sum(nil))!=want{return fmt.Errorf("Electron checksum mismatch; nothing was installed")};return nil}
func extract(archive,root string)error{z,e:=zip.OpenReader(archive);if e!=nil{return e};defer z.Close();for _,f:=range z.File{if f.Mode()&os.ModeSymlink!=0{return fmt.Errorf("unexpected symlink in runtime")};name:=filepath.FromSlash(f.Name);if !filepath.IsLocal(name){return fmt.Errorf("invalid archive path: %s",name)};out:=filepath.Join(root,name);if f.FileInfo().IsDir(){if e=os.MkdirAll(out,0755);e!=nil{return e};continue};if e=os.MkdirAll(filepath.Dir(out),0755);e!=nil{return e};r,e:=f.Open();if e!=nil{return e};w,e:=os.OpenFile(out,os.O_CREATE|os.O_TRUNC|os.O_WRONLY,0644);if e!=nil{r.Close();return e};_,e=io.Copy(w,r);r.Close();ce:=w.Close();if e!=nil{return e};if ce!=nil{return ce}};return nil}
func copyApp(root string)error{return fs.WalkDir(application,"app",func(p string,d fs.DirEntry,e error)error{if e!=nil{return e};if d.IsDir(){return nil};b,e:=application.ReadFile(p);if e!=nil{return e};return os.WriteFile(filepath.Join(root,filepath.Base(p)),b,0644)})}
func run()error{if runtime.GOOS!="windows"{return fmt.Errorf("Windows installer only")};base:=os.Getenv("LOCALAPPDATA");if base==""{return fmt.Errorf("LOCALAPPDATA not available")};root:=filepath.Join(base,"VitalTournamentExplorer","electron-"+appVersion);exe:=filepath.Join(root,"VitalTournamentExplorer.exe");if _,e:=os.Stat(exe);e==nil{if _,e=os.Stat(filepath.Join(root,"resources","app","main.cjs"));e==nil{return launch(exe)}};if e:=os.MkdirAll(filepath.Dir(root),0755);e!=nil{return e};tmp,e:=os.MkdirTemp(filepath.Dir(root),"install-");if e!=nil{return e};defer os.RemoveAll(tmp);name:="electron-v"+version+"-win32-x64.zip";url:="https://github.com/electron/electron/releases/download/v"+version+"/";fmt.Println("Fetching official Electron release and checksum...");hash,e:=checksum(url+"SHASUMS256.txt",name);if e!=nil{return e};archive:=filepath.Join(tmp,"runtime.zip");if e=download(url+name,archive,hash);e!=nil{return e};fmt.Println("Checksum verified. Extracting desktop runtime...");stage:=filepath.Join(tmp,"runtime");if e=os.MkdirAll(stage,0755);e!=nil{return e};if e=extract(archive,stage);e!=nil{return e};app:=filepath.Join(stage,"resources","app");if e=os.MkdirAll(app,0755);e!=nil{return e};if e=copyApp(app);e!=nil{return e};if e=os.Remove(filepath.Join(stage,"resources","default_app.asar"));e!=nil&&!os.IsNotExist(e){return e};if e=os.Rename(filepath.Join(stage,"electron.exe"),filepath.Join(stage,"VitalTournamentExplorer.exe"));e!=nil{return e};if _,e=os.Stat(root);e==nil{return fmt.Errorf("installation directory already exists but is incomplete: %s",root)};if e=os.Rename(stage,root);e!=nil{return e};fmt.Println("Installed to",root);return launch(exe)}
func launch(exe string)error{cmd:=exec.Command(exe);cmd.Dir=filepath.Dir(exe);if e:=cmd.Start();e!=nil{return e};fmt.Println("Launching Vital Tournament Explorer. You can reopen it using this downloader.");return cmd.Process.Release()}
func main(){fmt.Println("Vital Tournament Explorer v3.2.0 - Electron desktop installer\nWindows x64 | no Edge, Python or Node installation needed\n");if e:=run();e!=nil{fmt.Println("\nInstallation failed:",e);fmt.Println("Press Enter to close.");fmt.Scanln();os.Exit(1)}}
