package main

import (
 "bufio"
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
 "runtime"
 "sort"
 "strings"
 "time"
)

var version = "0.1.1"
type theme struct { Name, Accent, Soft string }
type prefs struct { Theme string }

var themes = map[string]theme{
 "ocean": {Name:"Ocean", Accent:"36", Soft:"96"},
 "sakura": {Name:"Sakura", Accent:"35", Soft:"95"},
 "sunset": {Name:"Sunset", Accent:"33", Soft:"93"},
 "forest": {Name:"Forest", Accent:"32", Soft:"92"},
 "lavender": {Name:"Lavender", Accent:"95", Soft:"35"},
 "mono": {Name:"Mono", Accent:"37", Soft:"90"},
}
var safeArg = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9+._?=:/@#-]*$")

func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
 if len(args)==0 { banner(); help(); return 0 }
 cmd, rest := strings.ToLower(args[0]), args[1:]
 switch cmd {
 case "help","-h","--help": banner(); help()
 case "version","-v","--version": fmt.Printf("Aqua for NixOS %s\n",version)
 case "doctor": return doctor()
 case "self-install": return selfInstall()
 case "install","add": return install(rest)
 case "remove","uninstall","purge": return remove(rest)
 case "reinstall": return reinstall(rest)
 case "search": return search(rest)
 case "info","show": return info(rest)
 case "list","ls","installed": return listPackages(rest)
 case "update","refresh": return update()
 case "upgrade","up": return upgrade(rest)
 case "rollback": return rollback()
 case "history": return history(rest)
 case "generations": return generations()
 case "clean","gc": return garbageCollect(rest)
 case "path": return showPath(rest)
 case "size": return showSize(rest)
 case "optimise","optimize": return optimiseStore()
 case "run": return nixRun(rest)
 case "shell": return nixShell(rest)
 case "build": if len(rest)!=1 { return usage("aqua build <flake-ref>") }; return nix("build",rest[0])
 case "system": return systemCommand(rest)
 case "theme": return themeCommand(rest)
 case "profile": return profileCommand(rest)
 case "completion": return completion(rest)
 default: fmt.Fprintf(os.Stderr,"Unknown command: %s\nRun 'aqua help' for commands.\n",cmd); return 2
 }
 return 0
}

func banner() {
 fmt.Printf("%s",color("accent"))
 fmt.Println("    /\\_/\\")
 fmt.Println("   ( o.o )   AQUA FOR NIXOS")
 fmt.Println("    > ^ <    package management, made familiar")
 fmt.Print(reset())
}
func help() {
 fmt.Printf("%sPackage operations%s\n",color("accent"),reset())
 fmt.Println("  install <pkg...>       Install packages")
 fmt.Println("  remove <pkg...>        Remove packages from the Aqua profile")
 fmt.Println("  reinstall <pkg...>     Reinstall packages")
 fmt.Println("  search <query>         Search Nixpkgs")
 fmt.Println("  info <pkg>             Show package information")
 fmt.Println("  list                   List installed profile packages")
 fmt.Println("  update | upgrade       Refresh metadata | upgrade packages")
 fmt.Println("  rollback | history     Roll back or inspect profile generations")
 fmt.Println("  profile diff           Compare profile generation closures")
 fmt.Println("  profile prune [Nd]     Remove old profile history (default: 30d)")
 fmt.Println("  generations            List NixOS system generations")
 fmt.Println()
 fmt.Printf("%sNix tools%s\n",color("accent"),reset())
 fmt.Println("  run <flake-ref>        Run without installing")
 fmt.Println("  shell <pkg...>         Open a temporary package shell")
 fmt.Println("  build <flake-ref>      Build a flake output")
 fmt.Println("  path <pkg>             Resolve a package to its Nix store path")
 fmt.Println("  size <pkg>             Show the package closure size")
 fmt.Println("  clean [--dry-run]      Preview or collect unreachable store paths")
 fmt.Println("  optimise               Optimise duplicate Nix store paths")
 fmt.Println("  system switch|boot|test|dry-build|rollback")
 fmt.Println()
 fmt.Printf("%sAqua%s\n",color("accent"),reset())
 fmt.Println("  theme list|set <name>  Manage Aqua's six themes")
 fmt.Println("  doctor                 Diagnose NixOS and Nix")
 fmt.Println("  profile                Show the active package profile")
 fmt.Println("  completion bash|zsh|fish")
 fmt.Println("  version | help")
 fmt.Println("\nQuick start: sudo aqua install htop")
 fmt.Println("User profile: aqua install ripgrep")
}

func profilePath() string {
 if p:=strings.TrimSpace(os.Getenv("AQUA_PROFILE")); p!="" { return p }
 if os.Geteuid()==0 {
  state:=strings.TrimSpace(os.Getenv("NIX_STATE_DIR"))
  if state=="" { state="/nix/var/nix" }
  return rootProfilePath(state)
 }
 home,err:=os.UserHomeDir()
 if err!=nil { return "/var/empty/.nix-profile" }
 if state:=strings.TrimSpace(os.Getenv("XDG_STATE_HOME")); state!="" {
  return profilePathForUser(state)
 }
 return filepath.Join(home,".nix-profile")
}

func profilePathForUser(stateHome string) string {
 return filepath.Join(stateHome,"nix","profiles","profile")
}

func rootProfilePath(stateDir string) string {
 modern:=filepath.Join(stateDir,"profiles","per-user","root","profile")
 legacy:=filepath.Join(stateDir,"profiles","default")
 if _,err:=os.Lstat(modern); err==nil { return modern }
 if _,err:=os.Lstat(legacy); err==nil { return legacy }
 return modern
}
func scope() string {
 if os.Getenv("AQUA_PROFILE")!="" { return "custom profile" }
 if os.Geteuid()==0 { return "root profile" }
 return "current user"
}
func legacyProfile() bool {
 p:=profilePath()
 _,oldErr:=os.Stat(filepath.Join(p,"manifest.nix"))
 _,newErr:=os.Stat(filepath.Join(p,"manifest.json"))
 return oldErr==nil && newErr!=nil
}
func nixArgs(args ...string) []string { return append([]string{"--extra-experimental-features","nix-command flakes"},args...) }
func nix(args ...string) int { return command("nix",nixArgs(args...)...) }
func profile(sub string,args ...string) int {
 base:=[]string{"profile",sub,"--profile",profilePath()}
 return nix(append(base,args...)...)
}
func command(name string,args ...string) int {
 c:=exec.Command(name,args...); c.Stdin=os.Stdin; c.Stdout=os.Stdout; c.Stderr=os.Stderr
 if err:=c.Run(); err!=nil {
  var e *exec.ExitError
  if errors.As(err,&e) { return e.ExitCode() }
  fmt.Fprintf(os.Stderr,"Aqua: cannot run %s: %v\n",name,err); return 1
 }
 return 0
}
func confirm(message string) bool {
 info,err:=os.Stdin.Stat()
 if err!=nil || info.Mode()&os.ModeCharDevice==0 { fmt.Fprintln(os.Stderr,"Aqua needs an interactive terminal to confirm this operation."); return false }
 fmt.Printf("%s? [y/N] ",message)
 answer,_:=bufio.NewReader(os.Stdin).ReadString('\n')
 answer=strings.ToLower(strings.TrimSpace(answer))
 return answer=="y" || answer=="yes"
}
func validate(args []string) error {
 if len(args)==0 { return errors.New("provide at least one package name or Nix installable") }
 for _,a:=range args { if !safeArg.MatchString(a)||strings.HasPrefix(a,"-") { return fmt.Errorf("invalid package argument %q",a) } }
 return nil
}
func installable(s string) string {
 if strings.Contains(s,"#")||strings.HasPrefix(s,"github:")||strings.HasPrefix(s,"git+")||strings.HasPrefix(s,"path:") { return s }
 return "nixpkgs#"+s
}
func hasChannel() bool {
 out,err:=exec.Command("nix-channel","--list").Output(); if err!=nil { return false }
 for _,line:=range strings.Split(string(out),"\n") { f:=strings.Fields(line); if len(f)>0&&f[0]=="nixos" { return true } }
 return false
}
func buildPath(ref string) (string,error) {
 c:=exec.Command("nix",nixArgs("build","--no-link","--print-out-paths",ref)...); c.Stderr=os.Stderr
 out,err:=c.Output(); if err!=nil { return "",err }
 for _,p:=range strings.Fields(string(out)) { if strings.HasPrefix(p,"/nix/store/") { return p,nil } }
 return "",fmt.Errorf("Nix returned no store output for %s",ref)
}
func selfInstall() int {
 exe,err:=os.Executable(); if err!=nil { fmt.Fprintln(os.Stderr,err); return 1 }
 if p,e:=filepath.EvalSymlinks(exe); e==nil { exe=p }
 store:=filepath.Dir(filepath.Dir(exe))
 if !strings.HasPrefix(store,"/nix/store/") { fmt.Fprintln(os.Stderr,"Run self-install from the Aqua Nix flake app."); return 1 }
 fmt.Printf("Aqua will install from %s into %s (%s).\n",store,profilePath(),scope())
 if !confirm("Install Aqua into this profile") { return 1 }
 if legacyProfile() { return command("nix-env","--install","--profile",profilePath(),store) }
 return profile("install",store)
}
func install(args []string) int {
 if err:=validate(args); err!=nil { fmt.Fprintln(os.Stderr,err); return 2 }
 refs:=make([]string,len(args)); for i,a:=range args { refs[i]=installable(a) }
 fmt.Printf("%sAqua install plan%s\nProfile: %s (%s)\n",color("accent"),reset(),profilePath(),scope())
 for _,r:=range refs { fmt.Printf("  + %s\n",r) }
 legacyAttr:=legacyProfile()&&hasChannel()
 attrs:=make([]string,0,len(args))
 if legacyAttr {
  for _,a:=range args { if strings.ContainsAny(a,"#:/") { legacyAttr=false; break }; attrs=append(attrs,"nixos."+a) }
 }
 if legacyAttr {
  for _, attr := range attrs {
   if c:=command("nix-env","--install","--dry-run","--profile",profilePath(),"--attr",attr); c!=0 { return c }
  }
 } else {
  for _,r:=range refs { if c:=nix("build","--dry-run","--no-link",r); c!=0 { return c } }
 }
 if !confirm("Continue with package installation") { return 1 }
 if legacyAttr {
  for _, attr := range attrs {
   if c:=command("nix-env","--install","--profile",profilePath(),"--attr",attr); c!=0 { return c }
  }
  return 0
 }
 if legacyProfile() {
  paths:=make([]string,0,len(refs))
  for _,r:=range refs { p,err:=buildPath(r); if err!=nil { fmt.Fprintln(os.Stderr,err); return 1 }; paths=append(paths,p) }
  return command("nix-env",append([]string{"--install","--profile",profilePath()},paths...)...)
 }
 return profile("install",refs...)
}
func remove(args []string) int {
 if err:=validate(args); err!=nil { fmt.Fprintln(os.Stderr,err); return 2 }
 fmt.Printf("Remove from %s (%s): %s\n",profilePath(),scope(),strings.Join(args,", "))
 if !confirm("Remove these profile entries") { return 1 }
 for _,p:=range args {
  var c int
  if legacyProfile() { c=command("nix-env","--uninstall","--profile",profilePath(),p) } else { c=profile("remove",p) }
  if c!=0 { return c }
 }
 return 0
}
func reinstall(args []string) int {
 if err:=validate(args); err!=nil { fmt.Fprintln(os.Stderr,err); return 2 }
 refs:=make([]string,len(args))
 for i,p:=range args {
  refs[i]=installable(p)
  if c:=nix("build","--dry-run","--no-link",refs[i]); c!=0 { return c }
 }
 if !confirm("Reinstall these packages in the active Aqua profile") { return 1 }
 paths:=make([]string,len(refs))
 for i,ref:=range refs {
  p,err:=buildPath(ref)
  if err!=nil { fmt.Fprintln(os.Stderr,err); return 1 }
  paths[i]=p
 }
 for i,name:=range args {
  if legacyProfile() {
   if c:=command("nix-env","--uninstall","--profile",profilePath(),name); c!=0 { return c }
   if c:=command("nix-env","--install","--profile",profilePath(),paths[i]); c!=0 { return c }
  } else {
   if c:=profile("remove",name); c!=0 { return c }
   if c:=profile("install",refs[i]); c!=0 { return c }
  }
 }
 return 0
}
func listPackages(args []string) int {
 if legacyProfile() { return command("nix-env",append([]string{"--query","--installed","--profile",profilePath()},args...)...) }
 return profile("list",args...)
}
func search(args []string) int {
 if len(args)==0 { return usage("aqua search <query>") }
 query:=strings.TrimSpace(strings.Join(args," "))
 if query=="" || strings.ContainsAny(query,"\r\n") || strings.HasPrefix(query,"-") {
  fmt.Fprintln(os.Stderr,"invalid search query")
  return 2
 }
 return nix("search","nixpkgs",query)
}
func info(args []string) int {
 if len(args)!=1 { return usage("aqua info <package>") }
 if err:=validate(args); err!=nil { fmt.Fprintln(os.Stderr,err); return 2 }
 name:=args[0]
 if i:=strings.LastIndex(name,"#"); i>=0 { name=name[i+1:] }
 if name=="" { return usage("aqua info <package>") }
 return nix("search","nixpkgs",regexp.QuoteMeta(name))
}
func update() int {
 fmt.Printf("%sRefreshing Nix package metadata...%s\n",color("accent"),reset())
 if legacyProfile()&&hasChannel() { return command("nix-channel","--update") }
 return nix("flake","metadata","nixpkgs","--refresh")
}
func supportsProfileUpgradeDryRun() bool {
 out,err:=exec.Command("nix","--version").Output()
 if err!=nil { return false }
 var major,minor int
 if _,err:=fmt.Sscanf(strings.TrimSpace(string(out)),"nix (Nix) %d.%d",&major,&minor); err!=nil { return false }
 return major>2 || (major==2 && minor>=36)
}

func upgrade(args []string) int {
 selected:=append([]string(nil),args...)
 if len(selected)==0 { selected=[]string{"--all"} }
 if legacyProfile() {
  dry:=append([]string{"--upgrade","--dry-run","--profile",profilePath()},selected...)
  if c:=command("nix-env",dry...); c!=0 { return c }
 } else if supportsProfileUpgradeDryRun() {
  dry:=append([]string{"--dry-run"},selected...)
  if c:=profile("upgrade",dry...); c!=0 { return c }
 } else {
  fmt.Println("This Nix version does not support a profile-upgrade preview; review the target profile before continuing.")
 }
 if !confirm("Apply these profile upgrades") { return 1 }
 if legacyProfile() {
  real:=append([]string{"--upgrade","--profile",profilePath()},selected...)
  return command("nix-env",real...)
 }
 return profile("upgrade",selected...)
}
func rollback() int {
 if !confirm("Roll back the active Aqua profile generation") { return 1 }
 if legacyProfile() { return command("nix-env","--rollback","--profile",profilePath()) }
 return profile("rollback")
}
func history(args []string) int {
 if legacyProfile() { return command("nix-env",append([]string{"--list-generations","--profile",profilePath()},args...)...) }
 return profile("history",args...)
}
func generations() int { return command("nix-env","--list-generations","--profile","/nix/var/nix/profiles/system") }
func garbageCollect(args []string) int {
 if len(args)>1 || (len(args)==1 && args[0]!="--dry-run") {
  return usage("aqua clean [--dry-run]")
 }
 fmt.Println("Nix removes store paths that are no longer reachable; old system generations are kept.")
 if c:=nix("store","gc","--dry-run"); c!=0 { return c }
 if len(args)==1 { return 0 }
 if !confirm("Run Nix store garbage collection") { return 1 }
 return nix("store","gc")
}

func optimiseStore() int {
 if !confirm("Optimise the Nix store by hard-linking identical files") { return 1 }
 return nix("store","optimise")
}

func showPath(args []string) int {
 if err:=validate(args); err!=nil { fmt.Fprintln(os.Stderr,err); return 2 }
 for _,name:=range args {
  p,err:=buildPath(installable(name))
  if err!=nil { fmt.Fprintln(os.Stderr,err); return 1 }
  fmt.Println(p)
 }
 return 0
}

func showSize(args []string) int {
 if err:=validate(args); err!=nil { fmt.Fprintln(os.Stderr,err); return 2 }
 for _,name:=range args {
  p,err:=buildPath(installable(name))
  if err!=nil { fmt.Fprintln(os.Stderr,err); return 1 }
  if c:=nix("path-info","--closure-size","--human-readable",p); c!=0 { return c }
 }
 return 0
}

func nixRun(args []string) int {
 if len(args)==0 { return usage("aqua run <package-or-flake-ref> [-- app-args...]") }
 target:=installable(args[0])
 rest:=append([]string(nil),args[1:]...)
 return nix(append([]string{"run",target},rest...)...)
}

func profileCommand(args []string) int {
 if len(args)==0 {
  fmt.Printf("Aqua profile: %s\nScope: %s\n",profilePath(),scope())
  return 0
 }
 switch args[0] {
 case "diff":
  return nix("profile","diff-closures","--profile",profilePath())
 case "history":
  return history(args[1:])
 case "prune","wipe-history":
  age:="30d"
  if len(args)>2 { return usage("aqua profile prune [Nd]") }
  if len(args)==2 {
   if !regexp.MustCompile("^[1-9][0-9]{0,3}d$").MatchString(args[1]) {
    return usage("aqua profile prune [Nd]")
   }
   age=args[1]
  }
  if legacyProfile() {
   if c:=command("nix-env","--delete-generations","--dry-run",age,"--profile",profilePath()); c!=0 { return c }
   if !confirm("Delete old profile generations older than "+age) { return 1 }
   return command("nix-env","--delete-generations",age,"--profile",profilePath())
  }
  if c:=profile("wipe-history","--dry-run","--older-than",age); c!=0 { return c }
  if !confirm("Delete old profile generations older than "+age) { return 1 }
  return profile("wipe-history","--older-than",age)
 default:
  return usage("aqua profile [diff|history|prune [Nd]]")
 }
}
func nixShell(args []string) int {
 if err:=validate(args); err!=nil { fmt.Fprintln(os.Stderr,err); return 2 }
 refs:=make([]string,len(args)); for i,a:=range args { refs[i]=installable(a) }
 return nix(append([]string{"shell"},refs...)...)
}
func systemCommand(args []string) int {
 if len(args)==0 { return usage("aqua system switch|boot|test|dry-build|rollback|generations") }
 if args[0]=="generations" { return generations() }
 if os.Geteuid()!=0 { fmt.Fprintln(os.Stderr,"Run system actions with sudo."); return 1 }
 valid:=map[string]bool{"switch":true,"boot":true,"test":true,"dry-build":true,"rollback":true}
 if !valid[args[0]] { fmt.Fprintln(os.Stderr,"unsupported system action"); return 2 }
 if args[0]=="switch"||args[0]=="boot"||args[0]=="test"||args[0]=="rollback" {
  if !confirm("Run NixOS system action "+args[0]) { return 1 }
 }
 if args[0]=="rollback" { return command("nixos-rebuild","switch","--rollback") }
 return command("nixos-rebuild",args...)
}
func doctor() int {
 banner(); fmt.Printf("%sAqua diagnostics%s\n",color("accent"),reset())
 checks:=[][]string{{"nix","--version"},{"nixos-version"},{"nixos-rebuild","--version"},{"nix-store","--version"}}
 failed:=false
 for _,c:=range checks {
  if _,err:=exec.LookPath(c[0]); err!=nil { fmt.Printf("  [missing] %s\n",c[0]); failed=true; continue }
  out,err:=exec.Command(c[0],c[1:]...).CombinedOutput()
  if err!=nil { fmt.Printf("  [warning] %s: %s\n",c[0],strings.TrimSpace(string(out))); continue }
  line:=strings.SplitN(strings.TrimSpace(string(out)),"\n",2)[0]
  fmt.Printf("  %s[ok]%s %s — %s\n",color("accent"),reset(),c[0],line)
 }
 if runtime.GOOS!="linux" { failed=true }
 if _,err:=os.Stat("/etc/NIXOS"); err!=nil { fmt.Println("  [warning] /etc/NIXOS not found") }
 fmt.Printf("  Profile: %s\n  Scope: %s\n  Time: %s\n",profilePath(),scope(),time.Now().Format(time.RFC3339))
 if failed { return 1 }; fmt.Println("Aqua environment checks completed."); return 0
}
func themeCommand(args []string) int {
 if len(args)==0||args[0]=="list" {
  keys:=make([]string,0,len(themes)); for k:=range themes { keys=append(keys,k) }; sort.Strings(keys)
  current:=currentTheme(); fmt.Printf("Aqua theme: %s\n",current)
  for _,k:=range keys { mark:=" "; if k==current { mark="*" }; fmt.Printf(" %s %-10s %s\n",mark,k,themes[k].Name) }
  return 0
 }
 if len(args)!=2||args[0]!="set" { return usage("aqua theme list | aqua theme set <theme>") }
 if _,ok:=themes[args[1]]; !ok { fmt.Fprintln(os.Stderr,"unknown Aqua theme"); return 2 }
 p,err:=configPath(); if err!=nil { fmt.Fprintln(os.Stderr,err); return 1 }
 if err=os.MkdirAll(filepath.Dir(p),0700); err!=nil { fmt.Fprintln(os.Stderr,err); return 1 }
 b,_:=json.MarshalIndent(prefs{Theme:args[1]},"","  ")
 if err=os.WriteFile(p,append(b,'\n'),0600); err!=nil { fmt.Fprintln(os.Stderr,err); return 1 }
 fmt.Println("Aqua theme set to "+themes[args[1]].Name); return 0
}
func currentTheme() string {
 p,err:=configPath(); if err!=nil { return "ocean" }
 b,err:=os.ReadFile(p); if err!=nil { return "ocean" }
 var v prefs; if json.Unmarshal(b,&v)!=nil { return "ocean" }
 if _,ok:=themes[v.Theme]; !ok { return "ocean" }; return v.Theme
}
func configPath() (string,error) {
 if d:=os.Getenv("XDG_CONFIG_HOME"); d!="" { return filepath.Join(d,"aqua","config.json"),nil }
 h,err:=os.UserHomeDir(); if err!=nil { return "",err }
 return filepath.Join(h,".config","aqua","config.json"),nil
}
func color(which string) string {
 if os.Getenv("NO_COLOR")!="" { return "" }
 i,e:=os.Stdout.Stat(); if e!=nil||i.Mode()&os.ModeCharDevice==0 { return "" }
 t:=themes[currentTheme()]; if which=="soft" { return "\033["+t.Soft+"m" }; return "\033["+t.Accent+"m"
}
func reset() string {
 if os.Getenv("NO_COLOR")!="" { return "" }
 i,e:=os.Stdout.Stat(); if e!=nil||i.Mode()&os.ModeCharDevice==0 { return "" }
 return "\033[0m"
}
func completion(args []string) int {
 if len(args)!=1 { return usage("aqua completion bash|zsh|fish") }
 cmds:="install remove reinstall search info list update upgrade rollback history generations clean gc optimise path size run shell build system theme doctor profile version completion help"
 switch args[0] {
 case "bash": fmt.Printf("complete -W '%s' aqua\n",cmds)
 case "zsh": fmt.Printf("#compdef aqua\n_arguments '1:command:(%s)'\n",cmds)
 case "fish": fmt.Printf("complete -c aqua -f -a '%s'\n",cmds)
 default: return usage("supported shells: bash, zsh, fish")
 }
 return 0
}
func usage(s string) int { fmt.Fprintln(os.Stderr,"usage:",s); return 2 }
