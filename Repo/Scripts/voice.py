#!/usr/bin/env python3
# freecode's voice/deps sidecar. talks line-protocol over stdin/stdout so the
# go binary can keep one long-lived process around instead of shelling out
# per action. no third-party deps -- stdlib only.
import sys, shutil, subprocess, signal, os

# binary -> arch package name
DEPS = {
    "gcc": "gcc",
    "go": "go",
    "git": "git",
    "bash": "bash",
    "python3": "python",
    "pip3": "python-pip",
    "node": "nodejs",
    "npm": "npm",
    "nmcli": "networkmanager",
    "espeak-ng": "espeak-ng",
}

rec_proc = None

def check():
    missing = [b for b in DEPS if shutil.which(b) is None]
    pkgs = [DEPS[b] for b in missing]
    print("CHECK_RESULT " + ("none" if not missing else ",".join(missing)) + " | " + ",".join(pkgs), flush=True)

def install(pkgs):
    if not pkgs:
        print("INSTALL_DONE ok", flush=True)
        return
    try:
        r = subprocess.run(["sudo", "-n", "pacman", "-S", "--needed", "--noconfirm"] + pkgs,
                            stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=600)
        print("INSTALL_DONE " + ("ok" if r.returncode == 0 else "fail"), flush=True)
    except Exception:
        print("INSTALL_DONE fail", flush=True)

def rec_start(path):
    global rec_proc
    rec_stop()
    bin_ = shutil.which("arecord") or shutil.which("parecord")
    if not bin_:
        print("ERR no arecord/parecord found", flush=True)
        return
    try:
        rec_proc = subprocess.Popen([bin_, path], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        print("REC_STARTED", flush=True)
    except Exception as e:
        print("ERR " + str(e), flush=True)

def rec_stop(quiet=False):
    global rec_proc
    was_recording = rec_proc is not None
    if rec_proc and rec_proc.poll() is None:
        rec_proc.send_signal(signal.SIGINT)
        try:
            rec_proc.wait(timeout=3)
        except Exception:
            rec_proc.kill()
    rec_proc = None
    if was_recording and not quiet:
        print("REC_STOPPED", flush=True)

def say(text):
    bin_ = shutil.which("espeak-ng") or shutil.which("espeak")
    if not bin_:
        print("ERR espeak-ng not installed", flush=True)
        return
    try:
        # cute/high-pitched voice: faster, higher pitch
        subprocess.run([bin_, "-v", "en+f3", "-p", "80", "-s", "165", text],
                        stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=30)
        print("SAY_DONE", flush=True)
    except Exception as e:
        print("ERR " + str(e), flush=True)

def main():
    for line in sys.stdin:
        line = line.rstrip("\n")
        if not line:
            continue
        cmd, _, rest = line.partition(" ")
        if cmd == "CHECK":
            check()
        elif cmd == "INSTALL":
            install([p for p in rest.split(",") if p])
        elif cmd == "REC_START":
            rec_start(rest)
        elif cmd == "REC_STOP":
            rec_stop()
        elif cmd == "SAY":
            say(rest)
        elif cmd == "QUIT":
            rec_stop(quiet=True)
            break
        else:
            print("ERR unknown command " + cmd, flush=True)

if __name__ == "__main__":
    main()
