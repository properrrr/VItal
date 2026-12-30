"""Discover mods for review. Only an explicit maintainer decision can register one."""
import hashlib
import html
import json
import os
import re
import time
import zipfile
from collections import defaultdict
from pathlib import Path
from urllib.parse import quote, urlsplit

from collect_fingerprints import fetch, asset_url, PART, TAG, MB, MAX_REGISTRY

REG = Path("mod-registry.json")
QUEUE = Path("tools/mod-review.md")
ROOT = "https://github.com/properrrr/VItal"
EXT = re.compile(r"[a-zA-Z0-9_][a-zA-Z0-9_. +()-]{0,105}\.(asi|dll|luau?)", re.I)
IGNORE = {"version.dll","dinput8.dll","dxgi.dll","winmm.dll","dsound.dll","dbghelp.dll",
          "xinput1_3.dll","scripthookv.dll","viseloader.dll","carswap.dll"}
# Common runtime files and generic entry points bundled by unrelated projects.
# Leave existing approvals and explicitly reviewed file IDs intact.
BUNDLED = {"main.lua","main.luau","init.lua","init.luau","vicehook.dll","vise_core.dll",
           "phone_kit_runtime.luau","vicerpf_mods.dll","xinput1_4.dll","vise-luau.asi",
           "concentus.dll","naudio.core.dll","naudio.wasapi.dll","system.numerics.tensors.dll",
           "hid.dll","shvi_core.dll","webview2loader.dll","amd_fidelityfx_loader_dx12.dll","icuesdk.x64_2019.dll"}
LIMIT = 64 * MB
MAX_ROWS = 350  # allow for the initial PortWatch VI import; keep per-scan requests bounded
SITES = {"github.com":"", "codefloe.com":"codefloe:", "gitlab.com":"gitlab:"}


def project(repo):
    site, name = repo.split(":",1) if ":" in repo else ("github",repo)
    domain = {"github":"github.com","codefloe":"codefloe.com","gitlab":"gitlab.com"}[site]
    bits = name.split("/")
    if not 2 <= len(bits) <= (10 if site == "gitlab" else 2) or len(name)>220 or any(
            not PART.fullmatch(b) or ".." in b or b.endswith(".") for b in bits):
        raise ValueError("invalid repository")
    return "https://"+domain+"/"+name


def feed(url):
    with fetch(url, 8*MB)[0] as src:
        return json.load(src)


def portwatch_vi_projects(data, *, live):
    """Use only public, listed GitHub identifiers. Never fetch a supplied URL."""
    mods = data.get("mods") if isinstance(data, dict) else None
    if not isinstance(mods, list) or len(mods) > 5000:
        raise ValueError("invalid PortWatch VI catalogue")
    for item in mods:
        if not isinstance(item, dict) or item.get("forge", "github") != "github":
            continue
        if item.get("status", "listed") != "listed" or item.get("category") == "launchers":
            continue
        name = item.get("repo")
        if not isinstance(name, str) or ":" in name or name.count("/") != 1:
            continue
        try:
            url = project(name)
        except ValueError:
            continue
        if live:
            link = item.get("repoUrl")
            if item.get("forge") != "github" or item.get("status") != "listed":
                continue
            if not isinstance(link, str) or link.rstrip("/").lower() != url.lower():
                continue
        gh = item.get("gh")
        if isinstance(gh, dict) and gh.get("archived"):
            continue
        yield url


def sources():
    found = defaultdict(set)
    def add(link, source):
        try:
            u = urlsplit(link)
            name = u.path.strip("/").split("/-/releases")[0].split("/releases")[0].removesuffix(".git")
            repo = SITES[u.netloc]+name
            if u.scheme=="https" and project(repo) and repo.lower()!="properrrr/vital":
                found[repo.lower()].add((repo,source))
        except (KeyError,ValueError):
            pass

    def portwatch():
        with fetch("https://portwatchvi.com/mods",8*MB)[0] as src:
            markup = src.read().decode("utf-8","replace")
        for link in re.findall(r'(?:data-repo|data-source\s+href)=["\x27]([^"\x27]+)',markup):
            add(html.unescape(link),"PortWatch")

    def portwatch_vi():
        # The live list takes precedence over the cached snapshot. A removed
        # listing should not return just because it is still in the snapshot.
        try:
            links = list(portwatch_vi_projects(feed("https://portwatch-vi.xyz/api/lab/mods"), live=True))
        except Exception:
            links = portwatch_vi_projects(feed("https://portwatch-vi.xyz/data/mods.json"), live=False)
        for link in links:
            add(link, "PortWatch VI")

    def aviary():
        directory = feed("https://raw.githubusercontent.com/CrumbleCode/aVIary-registry/published/index.json")
        for mod in directory["mods"]:
            if mod.get("kind")=="mod" and mod.get("homepage"):
                add(mod["homepage"],"aVIary")

    def github():
        query=quote('gta6 OR "gta vi" OR "gta 6" fork:false archived:false')
        for p in feed("https://api.github.com/search/repositories?q="+query+"&sort=updated&per_page=50")["items"]:
            if re.search(r"mod|plugin|\.asi|vise|vodka|script|trainer",str(p.get("description"))+p["full_name"],re.I):
                add(p["html_url"],"GitHub")

    def codefloe():
        for term in ("gta6","gta","vice","vodka","leonida"):
            for p in feed("https://codefloe.com/api/v1/repos/search?limit=30&q="+term)["data"]:
                if re.search(r"gta[ _-]?(vi|6)|vodka|leonida|kerosene|grand theft auto (vi|6)",
                             p["full_name"]+" "+str(p.get("description")),re.I):
                    add("https://codefloe.com/"+p["full_name"],"Codefloe")

    for func in (portwatch_vi,portwatch,aviary,github,codefloe):
        try:
            func()
        except Exception as exc:
            print(f"::warning::{func.__name__} unavailable ({type(exc).__name__})")
        print(func.__name__,len(found),"unique repositories so far")
    if not found:
        raise RuntimeError("no discovery feeds available")
    return [(sorted(group)[0][0],sorted({x[1] for x in group})) for group in found.values()]


def latest(repo):
    base = project(repo)
    if base.startswith("https://gitlab.com/"):
        api="https://gitlab.com/api/v4/projects/"+quote(repo[7:],safe="")
        p=feed(api)
        if p.get("forked_from_project") or p.get("visibility")!="public":
            return None
        endpoint=api+"/releases?per_page=5"
        full=p["path_with_namespace"]
    else:
        code=repo.startswith("codefloe:")
        api=("https://codefloe.com/api/v1/repos/"+repo[9:] if code else
             "https://api.github.com/repos/"+repo)
        p=feed(api)
        endpoint=api+("/releases?limit=5" if code else "/releases?per_page=5")
        full=p["full_name"]
    if full.lower()!=repo.split(":")[-1].lower() or any(p.get(k) for k in
            ("fork","archived","private","mirror","disabled")):
        return None
    return next((r for r in feed(endpoint) if TAG.fullmatch(r.get("tag_name",""))
                 and not any(r.get(k) for k in ("draft","prerelease","upcoming_release"))
                 and not re.search("alpha|beta|preview|nightly|rc[0-9.]",r["tag_name"],re.I)),None)


def eligible(name):
    return bool(EXT.fullmatch(name) and ".." not in name and name.lower() not in IGNORE
                and not name.lower().startswith(("vcruntime","msvcp","libgcc","api-ms-win-")))


def inspect_release(repo, release, download=fetch):
    """Read bounded archives in memory. No member paths are written or executed."""
    assets=release["assets"]
    if isinstance(assets,dict):
        assets=assets.get("links",[])
    relevant=[a for a in assets if eligible(a["name"]) or (a["name"].lower().endswith(".zip")
              and not re.search(r"source|\bsrc\b|sdk|linux|debug",a["name"],re.I))]
    if not 1<=len(relevant)<=4:
        return {}
    budget=2*LIMIT
    hashes=defaultdict(set)
    for a in relevant:
        if a.get("size",1)>min(budget,LIMIT):
            return {}
        stream,size,digest=download(asset_url(repo,release["tag_name"],a),min(budget,LIMIT))
        with stream:
            budget-=size
            if not size or size!=a.get("size",size) or (a.get("digest") and a["digest"]!="sha256:"+digest):
                return {}
            if eligible(a["name"]):
                hashes[a["name"].lower()].add(digest)
                continue
            with zipfile.ZipFile(stream) as z:
                if len(z.filelist)>4000:
                    return {}
                for f in z.infolist():
                    parts=f.filename.lower().replace("\\","/").split("/")
                    name=parts[-1]
                    if not eligible(name) or any(p in ("",".","..","source","src","tools","lib","sdk","dependencies","examples","tests") for p in parts[:-1]):
                        continue
                    if f.compress_type not in (0,8) or not 0<f.file_size<=min(LIMIT,budget):
                        return {}
                    budget-=f.file_size
                    raw=z.read(f)
                    if len(raw)!=f.file_size:
                        return {}
                    hashes[name].add(hashlib.sha256(raw).hexdigest())
    if len(hashes)>6:
        return {}
    return {p:next(iter(h)) for p,h in hashes.items() if len(h)==1}


def key(row):
    return hashlib.sha256(json.dumps(row[:4],separators=(",",":")).encode()).hexdigest()[:12]


def read_queue():
    if not QUEUE.exists():
        return {},set()
    text=QUEUE.read_text()
    state=json.loads(text.split("<!-- queue-state\n",1)[1].split("\n-->",1)[0])
    rows={key(row):row for row in state["pending"]}
    return rows,set(state["dismissed"])


def render(reg,rows,dismissed):
    used={p.lower().split("/")[-1] for m in reg["mods"] for p in m["paths"]}
    lines=["# Mod review queue","",
           f"[Review in GitHub Actions]({ROOT}/actions/workflows/discover-mods.yml) · [Live registry](../mod-registry.json)","",
           "Candidates are unverified. Check the project and filename before approving. Each ID covers one file. Select all wanted IDs for a project together. Approval or dismissal closes the whole project. Use **refresh** on an ID to recheck that project after a release changes.",
           "Choose **Run workflow** on **main**, select **approve** or **dismiss**, and paste one or more IDs separated by commas. Leave the action on **scan** to refresh only.","",
           "A shared name needs extra review. Dismissed projects stay out of future scans. Approved entries receive future fingerprints automatically.","",
           f"## Pending ({len(rows)})","",
           "| ID | Project | Release | File | Found via | Review |","|---|---|---|---|---|---|"]
    for ident,row in sorted(rows.items(), key=lambda pair:pair[1][0].lower()):
        repo,tag,path,sha,via=row
        warning="Shared filename" if path in used or sum(r[2]==path for r in rows.values())>1 else "Pending"
        url=project(repo)
        link=url+("/-/releases/" if repo.startswith("gitlab:") else "/releases/tag/")+tag
        lines.append(f"| `{ident}` | [{repo}]({url}) | [{tag}]({link}) | `{path}` | {', '.join(via)} | {warning} |")
    state={"pending":sorted(rows.values()),"dismissed":sorted(dismissed)}
    return "\n".join(lines)+"\n\n<!-- queue-state\n"+json.dumps(state,sort_keys=True).replace("--","\\u002d\\u002d")+"\n-->\n"


def candidate_file(repo, path):
    if path in BUNDLED or path.startswith("microsoft.web.webview2."):
        return False
    if path in {"ifruit_store.dll","ifruit-companion.asi","kerosene.asi"}:
        stem = path.rsplit(".",1)[0].replace("_","-")
        return stem in repo.rsplit("/",1)[-1].lower().replace("_","-")
    return True


def scan(reg, rows, dismissed, candidates):
    known={m["repo"].lower() for m in reg["mods"]}
    rows={i:r for i,r in rows.items() if r[0].lower() not in known}
    skip=known|dismissed|{r[0].lower() for r in rows.values()}
    pool=[item for item in candidates if item[0].lower() not in skip]
    # Rotate the bounded sample so unavailable projects never block the backlog.
    seed=str(int(time.time()//21600))
    pool.sort(key=lambda item:hashlib.sha256((seed+item[0]).encode()).digest())
    # Give each feed a share of the sample even with a large directory backlog.
    selected=[]
    for source in ("PortWatch VI","Codefloe","GitHub","PortWatch","aVIary"):
        selected.extend([item for item in pool if source in item[1] and item not in selected][:3])
    selected.extend([item for item in pool if item not in selected])
    for repo,via in selected[:16]:
        if len(rows)>=MAX_ROWS:
            break
        try:
            release=latest(repo)
            if not release:
                continue
            items={p:h for p,h in inspect_release(repo,release).items() if candidate_file(repo,p)}
            if len(items)+len(rows)>MAX_ROWS:
                continue
            for path,sha in items.items():
                row=[repo,release["tag_name"],path,sha,via]
                rows[key(row)]=row
        except Exception as exc:
            print(f"Skipped {repo} ({type(exc).__name__})")
    return rows


def decide(reg,rows,dismissed,action,ids):
    if action not in ("approve","dismiss","refresh") or not ids or not ids<=rows.keys():
        raise ValueError("choose valid pending IDs")
    if action=="refresh":
        projects={rows[i][0]:rows[i][4] for i in ids}
        keep={i:r for i,r in rows.items() if r[0] not in projects}
        refreshed=scan(reg,keep,dismissed,list(projects.items()))
        if not projects.keys()<={r[0] for r in refreshed.values()}:
            raise ValueError("refresh incomplete; queue unchanged")
        return refreshed
    approved={}
    for ident in sorted(ids):
        repo,tag,path,sha,_=rows[ident]
        if action=="dismiss":
            dismissed.add(repo.lower())
        else:
            if not eligible(path) or any(m["repo"].lower()==repo.lower() for m in reg["mods"]):
                raise ValueError("invalid or already registered project")
            if repo not in approved:
                release=latest(repo)
                if not release or release["tag_name"]!=tag:
                    raise ValueError("release changed; review again")
                approved[repo]=(release,inspect_release(repo,release),[])
            release,files,paths=approved[repo]
            if files.get(path)!=sha or release["tag_name"]!=tag:
                raise ValueError("file changed; review again")
            paths.append(path)
    for repo,(release,files,paths) in approved.items():
        reg["mods"].append(dict(repo=repo,name=repo.split("/")[-1],paths=sorted(paths),
           fingerprints=[dict(kind="file",path=p,tag=release["tag_name"],sha256=files[p]) for p in sorted(paths)]))
    return {i:r for i,r in rows.items() if r[0] not in approved and r[0].lower() not in dismissed}


def main():
    reg=json.loads(REG.read_bytes())
    rows,dismissed=read_queue()
    action=os.environ.get("DECISION") or "scan"
    if action=="scan":
        rows=scan(reg,rows,dismissed,sources())
    else:
        ids={s for s in re.split(r"[,\s]+",os.environ.get("REVIEW_IDS","").lower()) if s}
        rows=decide(reg,rows,dismissed,action,ids)
    if action=="approve":
        raw=(json.dumps(reg,indent=2,ensure_ascii=False)+"\n").encode()
        if len(reg["mods"])>500 or len(raw)>MAX_REGISTRY:
            raise ValueError("registry size limit")
        REG.write_bytes(raw)
    QUEUE.write_text(render(reg,rows,dismissed))
    print(len(rows),"pending files")


if __name__=="__main__":
    main()
