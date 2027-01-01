#!/usr/bin/env python3
"""End-to-end tests for xogram native updater scripts (backup, update, rollback)."""

import json
import os
import re
import shutil
import subprocess
import tempfile
import time

REPO_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CPP_PATH = os.path.join(
    REPO_ROOT,
    "client/Telegram/SourceFiles/xogram/updater/xogram_updater.cpp",
)


def sh_quote(value: str) -> str:
    return "'" + value.replace("'", "'\\''") + "'"


def main() -> None:
    src = open(CPP_PATH, "r", encoding="utf-8").read()

    ps_blocks = re.findall(r'uR"PS\((.*?)\)PS"_q', src, re.S)
    cmd_blocks = re.findall(r'uR"CMD\((.*?)\)CMD"_q', src, re.S)
    sh_blocks = re.findall(r'uR"SH\((.*?)\)SH"_q', src, re.S)

    assert len(ps_blocks) == 2, f"Expected 2 PS blocks, got {len(ps_blocks)}"
    assert len(cmd_blocks) == 1, f"Expected 1 CMD block, got {len(cmd_blocks)}"
    assert len(sh_blocks) == 4, f"Expected 4 SH blocks, got {len(sh_blocks)}"

    rollback_ps1, apply_ps1 = ps_blocks
    rollback_cmd = cmd_blocks[0]
    appimg_rollback_sh, appimg_apply_sh, local_rollback_sh, local_apply_sh = sh_blocks

    # 1. Static checks on Windows PowerShell & CMD scripts
    for name, body in [("rollback.ps1", rollback_ps1), ("apply_update.ps1", apply_ps1)]:
        assert body.count("{") == body.count("}"), f"{name}: unbalanced braces"
        assert body.count("(") == body.count(")"), f"{name}: unbalanced parens"
        for prot in ["'tdata'", "'xogram'", "'notes'", "'dumps'"]:
            assert prot in body, f"{name}: missing protected dir {prot}"
    assert "Move-WithRetry" in apply_ps1, "apply_update.ps1 missing Move-WithRetry"
    assert "catch {" in apply_ps1, "apply_update.ps1 missing auto-rollback catch"
    assert "Remove-Item -LiteralPath $MetaPath" in rollback_ps1
    assert "chcp 65001" in rollback_cmd
    print("[PASS] Windows PowerShell & CMD backup/rollback scripts")

    tmp_base = tempfile.mkdtemp(prefix="xogram-updater-test-")
    try:
        # 2. Linux AppImage update + backup + rollback (with spaces & Cyrillic path)
        ai_dir = os.path.join(tmp_base, "папка с пробелами appimage")
        os.makedirs(ai_dir, exist_ok=True)
        target_ai = os.path.join(ai_dir, "xogram.AppImage")
        new_ai = os.path.join(tmp_base, "new.AppImage")
        backup_ai = os.path.join(ai_dir, ".xogram-backup")
        meta_src = os.path.join(tmp_base, "ai_meta.json")
        rb_src = os.path.join(tmp_base, "ai_rb.sh")
        ap_src = os.path.join(tmp_base, "ai_ap.sh")
        launch_log = os.path.join(tmp_base, "ai_launched.txt")

        with open(target_ai, "w", encoding="utf-8") as f:
            f.write(f"#!/usr/bin/env bash\necho v7.5.3 >> {sh_quote(launch_log)}\n")
        os.chmod(target_ai, 0o755)
        with open(new_ai, "w", encoding="utf-8") as f:
            f.write(f"#!/usr/bin/env bash\necho v7.5.4 >> {sh_quote(launch_log)}\n")
        os.chmod(new_ai, 0o755)
        with open(meta_src, "w", encoding="utf-8") as f:
            json.dump({"version": "7.5.3", "replacedBy": "7.5.4"}, f)

        with open(rb_src, "w", encoding="utf-8") as f:
            f.write(appimg_rollback_sh.replace("__TARGET__", sh_quote(target_ai)))
        os.chmod(rb_src, 0o755)

        ap_body = (
            appimg_apply_sh.replace("__TARGET__", sh_quote(target_ai))
            .replace("__NEW_FILE__", sh_quote(new_ai))
            .replace("__BACKUP_DIR__", sh_quote(backup_ai))
            .replace("__META_SRC__", sh_quote(meta_src))
            .replace("__ROLLBACK_SRC__", sh_quote(rb_src))
        )
        with open(ap_src, "w", encoding="utf-8") as f:
            f.write(ap_body)
        os.chmod(ap_src, 0o755)

        subprocess.run(["bash", "-n", rb_src], check=True)
        subprocess.run(["bash", "-n", ap_src], check=True)
        subprocess.run(["bash", ap_src, "0"], check=True)
        time.sleep(0.4)

        assert "v7.5.4" in open(target_ai, encoding="utf-8").read()
        assert "v7.5.3" in open(
            os.path.join(backup_ai, "xogram-backup.AppImage"), encoding="utf-8"
        ).read()
        assert os.path.isfile(os.path.join(backup_ai, "meta.json"))
        assert os.access(os.path.join(backup_ai, "rollback.sh"), os.X_OK)
        assert "v7.5.4" in open(launch_log, encoding="utf-8").read()

        subprocess.run(["bash", os.path.join(backup_ai, "rollback.sh"), "0"], check=True)
        time.sleep(0.4)
        assert "v7.5.3" in open(target_ai, encoding="utf-8").read()
        assert not os.path.exists(backup_ai)
        assert "v7.5.3" in open(launch_log, encoding="utf-8").read()
        print("[PASS] Linux AppImage update + backup + rollback + relaunch")

        # 3. Linux Local Install (~/.local/share/xogram-app) update + backup + rollback
        loc_install = os.path.join(tmp_base, "xogram-app")
        loc_backup = os.path.join(tmp_base, "xogram-app-backup")
        loc_staging_parent = os.path.join(tmp_base, "extract_stage")
        loc_extracted = os.path.join(loc_staging_parent, "squashfs-root")
        loc_dl = os.path.join(tmp_base, "downloaded.AppImage")
        loc_launcher = os.path.join(tmp_base, "launcher_xogram")
        loc_log = os.path.join(tmp_base, "loc_launched.txt")

        os.makedirs(loc_install, exist_ok=True)
        open(os.path.join(loc_install, "VERSION"), "w", encoding="utf-8").write("7.5.3")
        os.makedirs(loc_extracted, exist_ok=True)
        open(os.path.join(loc_extracted, "VERSION"), "w", encoding="utf-8").write("7.5.4")
        open(loc_dl, "w", encoding="utf-8").write("dummy")
        open(loc_launcher, "w", encoding="utf-8").write(
            f"#!/usr/bin/env bash\ncat {sh_quote(os.path.join(loc_install, 'VERSION'))} >> {sh_quote(loc_log)}\necho '' >> {sh_quote(loc_log)}\n"
        )
        os.chmod(loc_launcher, 0o755)

        lmeta = os.path.join(tmp_base, "loc_meta.json")
        lrb = os.path.join(tmp_base, "loc_rb.sh")
        lap = os.path.join(tmp_base, "loc_ap.sh")
        with open(lmeta, "w", encoding="utf-8") as f:
            json.dump({"version": "7.5.3", "replacedBy": "7.5.4"}, f)

        with open(lrb, "w", encoding="utf-8") as f:
            f.write(
                local_rollback_sh.replace("__INSTALL_DIR__", sh_quote(loc_install))
                .replace("__LAUNCHER__", sh_quote(loc_launcher))
            )
        os.chmod(lrb, 0o755)

        lap_body = (
            local_apply_sh.replace("__INSTALL_DIR__", sh_quote(loc_install))
            .replace("__BACKUP_DIR__", sh_quote(loc_backup))
            .replace("__EXTRACTED__", sh_quote(loc_extracted))
            .replace("__STAGING_PARENT__", sh_quote(loc_staging_parent))
            .replace("__DOWNLOADED__", sh_quote(loc_dl))
            .replace("__LAUNCHER__", sh_quote(loc_launcher))
            .replace("__META_SRC__", sh_quote(lmeta))
            .replace("__ROLLBACK_SRC__", sh_quote(lrb))
        )
        with open(lap, "w", encoding="utf-8") as f:
            f.write(lap_body)
        os.chmod(lap, 0o755)

        subprocess.run(["bash", "-n", lrb], check=True)
        subprocess.run(["bash", "-n", lap], check=True)
        subprocess.run(["bash", lap, "0"], check=True)
        time.sleep(0.4)

        assert open(os.path.join(loc_install, "VERSION"), encoding="utf-8").read().strip() == "7.5.4"
        assert open(os.path.join(loc_backup, "VERSION"), encoding="utf-8").read().strip() == "7.5.3"
        assert not os.path.exists(loc_staging_parent)
        assert not os.path.exists(loc_dl)
        assert "7.5.4" in open(loc_log, encoding="utf-8").read()

        subprocess.run(["bash", os.path.join(loc_backup, "rollback.sh"), "0"], check=True)
        time.sleep(0.4)
        assert open(os.path.join(loc_install, "VERSION"), encoding="utf-8").read().strip() == "7.5.3"
        assert not os.path.exists(loc_backup)
        assert not os.path.exists(os.path.join(loc_install, "rollback.sh"))
        assert "7.5.3" in open(loc_log, encoding="utf-8").read()
        print("[PASS] Linux Local Install update + backup + rollback + relaunch")
    finally:
        shutil.rmtree(tmp_base, ignore_errors=True)

    print("ALL UPDATER TESTS PASSED!")


if __name__ == "__main__":
    main()
