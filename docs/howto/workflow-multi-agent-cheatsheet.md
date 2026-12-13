---
title: "Multi-Agent Workflow, Hotkeys, and Migration Cheat Sheet"
status: active
tags: [howto, workflow, hotkeys, handoff, migration, v2]
synapses: ["AGENTS.md", "README.md", ".agents/rules/jarn-core.md", ".agents/skills/jarn-consult/SKILL.md", ".agents/skills/jarn-framework-update/SKILL.md"]
---

# How-to: Multi-Agent Workflow, `,,` Hotkeys & Migration Cheat Sheet

- **Type**: Operational Playbook & Quick Reference [คู่มือใช้งานจริงฉบับย่อ]
- **Target Audience**: Developers and AI Coding Agents (`Gemini App Tasks`, `Antigravity agy`, `CLI Agents`, `Cloud Runners`)

## Overview & Objective
คู่มืออ้างอิงเร็วสำหรับระบบการทำงานข้าม Agent ของ **Jarn v2** ตั้งแต่การคุยออกแบบ Spec บนมือถือหรือคอมผ่าน **Gemini App (Task)**, การใช้คีย์ลัด 1-ต่อ-1 (`,,`), การส่งต่องานไปยัง **Antigravity (`agy`)** หรือเครื่องเช่า **Cloud ระยะสั้น** ไปจนถึงการอัปเกรดโปรเจกต์เก่าจาก Jarn v1 มาเป็น v2

## 1. Execution Lanes & Routing Matrix [การแบ่งช่องทางทำงาน]

| Lane | Primary Surface | Best For [งานที่เหมาะ] | Handoff Mechanism [วิธีส่งต่อ] |
| :--- | :--- | :--- | :--- |
| **Lane 1: Planner & Light Edit** | **Gemini App (Task)** *(Mac / Mobile ต่อ Connected Folder)* | ถกไอเดีย วาง `docs/specs/` หรือ `docs/adr/` (คุยภาษาไทยปนศัพท์เทคนิคได้เต็มที่) และแก้งานจุดเล็ก 1-3 ไฟล์ที่รอได้ | สั่ง `,,p` หรือ `,,a` ทำจบในตัว หรือกด `,,h` / `,,e` เพื่อส่งต่อ |
| **Lane 2: Deep IDE & Swarm** | **Antigravity (`agy`)** *(Interactive / Boost / Swarm)* | งานแก้โค้ดหลายโมดูล, ดู UI ผ่าน Browser Agent, ตรวจ Diff รายบรรทัด หรือแตก Subagents รันขนานตาม Wave | กด `,,h` จาก Gemini เพื่อเขียน `.scratch/<task>/` ลงดิสก์ Mac แล้วเปิด `agy` รันต่อทันที |
| **Lane 3: Heavy Compute** | **Ephemeral Cloud VM** *(เครื่องแรงเช่าระยะสั้น)* | Build/Test ชุดใหญ่, Benchmark, Compile หนัก หรือรัน Autonomous Swarm ที่กิน CPU/RAM สูง | กด `,,e` เขียนลง `docs/exp/` บน Branch แล้ว `git push` ไป `git clone` รันบน Cloud โดยไม่ต้องตั้ง `rsync` |

### Mobile Task Notes [ข้อควรจำเมื่อสั่งงานจากมือถือ]
- เมื่อเปิดโหมด **Task** บนมือถือแล้วเลือกโฟลเดอร์โปรเจกต์ของเครื่อง Mac คำสั่งอ่าน-เขียนไฟล์และรันเทสต์จะวิ่งกลับมาทำบนเครื่อง Mac จริง (เครื่อง Mac ต้องเปิดออนไลน์ ไม่พับจอหลับ)
- คำสั่งในเครื่องทั่วไปรันผ่านได้ทันที ส่วนคำสั่งที่ออกเน็ตจาก Shell (เช่น `git push`) จะมีการ์ดเด้งให้กดยืนยันสิทธิ์ออกเน็ตก่อน

## 2. Canonical 1-to-1 `,,` Hotkeys [ตารางคีย์ลัดมาตรฐาน]

ทุกคำสั่งใช้ตัวนำหน้า `,,` + ตัวอักษรเดี่ยว 1 ตัว แบบ **Case-Insensitive** (`,,a` มีค่าเท่ากับ `,,A`) พิมพ์ตอบสั้นๆ เดี่ยวๆ หรือพิมพ์ห้อยท้ายคำสั่งตั้งแต่ประโยคแรกก็ได้ (เช่น `ปรับ timeout เป็น 30s ,,a`)

| Hotkey | Command | Action & Behavior [พฤติกรรมตายตัว] |
| :--- | :--- | :--- |
| **`,,p`** | **Proceed** | อนุมัติแผนและเริ่มแก้ไฟล์ใน Working Tree + รัน `verify_cmd` แล้ว **หยุดรอให้ตรวจ Diff ก่อน Commit** |
| **`,,a`** | **Auto** | เข้าโหมด `autonomous` ลุยรวดเดียวจน `verify_cmd` ได้ Exit `0` พร้อม Commit อัตโนมัติโดยไม่หยุดถามซ้ำ |
| **`,,h`** | **Handoff (Local)** | ไม่แก้โค้ดในแชทปัจจุบัน — เขียน `.scratch/<task>/plan.md` + `packets/` เป็น **Machine-Dense English** ส่งต่อให้ `agy` (`,,h cloud` สำหรับแพ็กส่ง Cloud) |
| **`,,e`** | **Explore / Git Handoff** | บันทึกงานที่ยังคุยไม่จบ หรือแพ็กบริบทส่งข้ามเครื่องลง `docs/exp/YYMM-<seq>-<slug>.md` บน Branch แยก (ต้อง `git rm` ออกก่อน Merge เข้า `main`) |
| **`,,c`** | **Commit** | อนุมัติ Diff ปัจจุบันใน Working Tree แล้วสั่ง `git commit` ตามรูปแบบ Conventional Commits |
| **`,,m`** | **Merge** | รันด่านตรวจ `jarn-verify.sh` ครบทุกข้อ -> Merge เข้าสาขาหลักและล้าง Worktree ชั่วคราว |
| **`,,s`** | **Status** | สแกนชื่อไฟล์ใน `packets/` แบบ Zero-Token และสรุปสถานะงาน/Branch คงค้าง (`jarn-summary`) |
| **`,,t`** | **Test** | สั่งรัน `verify_cmd` ของ Subsystem ที่กำลังแตะทันที |
| **`,,d`** | **Discard** | ยกเลิกการแก้ไขที่ยังไม่ Commit ใน Working Tree (`git restore .`) |

- **Adaptive Checkpoint**: เมื่อคุยแผนจนนิ่ง (หากไม่ได้ห้อย `,,p` หรือ `,,a` มาตั้งแต่ต้น) AI จะเรียกปุ่มตัวเลือกแบบคลิกได้ของแอปเป็นอันดับแรก หากแอปนั้นไม่มี UI ปุ่มกดจะแสดงแถบข้อความ `[,,p] Proceed | [,,a] Auto | [,,h] Handoff | [,,e] Explore` แทน

## 3. Cross-Agent Handoff & Boost Recipes [สูตรส่งต่องาน]

- **Language Rule [กฎภาษาส่งต่อ]**: แชทคุยกับคนใช้ภาษาไทยได้ตามปกติ แต่ไฟล์ที่ AI ส่งต่อให้ AI (`.scratch/<task>/plan.md`, `packets/*.md`, `docs/exp/*.md`) ต้องเป็น **Machine-Dense English** เสมอ เพื่อประหยัด Token 2-3.5 เท่าและตรงกับชื่อ Symbol ในโค้ด

### Recipe A: Gemini App -> Antigravity (`agy`) บนเครื่องเดียวกัน (`,,h`)
- คุยแผนใน Gemini App จนลงตัวแล้วกดปุ่ม **Handoff (`,,h`)** หรือพิมพ์ `,,h`
- สลับมาที่ `agy` แล้ววางคำสั่งสั้นบรรทัดเดียวตามโหมดที่ต้องการ:
```text
# ทำและรันเทสต์จนครบแต่หยุดรอตรวจ Diff ก่อน Commit
resume .scratch/<task-slug>/plan.md ,,p

# ให้ agy แตก Subagents รันตาม Wave รวดเดียวจบพร้อม Commit
proceed .scratch/<task-slug>/plan.md ,,a
```

### Recipe B: พักงานที่คุยค้างไว้ หรือส่งงานข้ามเครื่องไป Cloud VM (`,,e`)
- พิมพ์ `,,e` เพื่อให้ AI แตก Branch (`exp/<slug>` หรือ `feat/<slug>`) และบันทึก `docs/exp/YYMM-<seq>-<slug>.md`
- Commit และ Push Branch ขึ้น Git Remote จากนั้นบนเครื่อง Cloud เช่าระยะสั้นรันเพียง:
```sh
git clone -b <branch> <repo-url> && cd <repo>
```
- สั่ง Agent บน Cloud อ่านไฟล์ `docs/exp/YYMM-<seq>-<slug>.md` แล้วรันงานต่อได้ทันที (เมื่อทำเสร็จหรือตกผลึกเข้า `docs/specs/` แล้ว ให้ `git rm docs/exp/YYMM-<seq>-<slug>.md` ก่อน Merge เข้า `main`)

### Chain-of-Command Rule (`agy` Boost & Parallel Subagents)
- **Boost / Scout Subagents** (ลูกทีมรุมหาวิธี): อ่านโค้ดอย่างเดียว (ไฟล์ทดลองเขียนลง `.scratch/<task>/tmp/<agent-id>/` เท่านั้น) ห้ามแก้โค้ดจริงและห้ามสั่ง Git Write ทุกชนิด รายงานผลขึ้นหาตัวหัวหน้าเท่านั้น
- **Worker Subagents** (ลูกทีมรับ `write_scope`): แก้เฉพาะใน `write_scope` + รัน `verify_cmd` จน Exit `0` แล้วส่ง `Executor Return Contract` (`PASS` / `BLOCKED` / `DISCOVERED`) ขึ้นหาหัวหน้า **ห้ามรัน `git commit` / `checkout` / `merge` และห้ามเปลี่ยนชื่อ `.done.md` เอง**
- **Top-Level Orchestrator** (ตัวหัวหน้าสูงสุดที่คุยกับคน): เป็นผู้เดียวที่ถือสิทธิ์สั่ง Git (`branch`, `commit`, `merge`) และเปลี่ยนชื่อไฟล์ใบงานเป็น `XXXX-<slug>.done.md`

## 4. Installing & Upgrading Projects [การติดตั้งและอัปเกรด]

Jarn v2 ใช้การ **ติดตั้งระดับเครื่องเป็นค่าเริ่มต้น (Global Default)** เพื่อไม่ให้มีไฟล์ `.agents/` ของ Jarn ปนในโปรเจคใหม่ ขณะที่ `AGENTS.md` (`agents-dependencies`) จะเป็นตัวตรวจเช็คว่าเครื่องนั้นลง Jarn ไว้แล้วหรือยัง:

- **1) ลงบนเครื่อง Mac ครั้งเดียว (Default) + สกิลกลาง Gemini App (`agents-preflight`):**
```sh
# ซิงก์สกิล [jarn X.Y.Z], กฎ agy, ชุด $HOME/.jarn/ (สำหรับ Gemini App Tasks) และ ~/.local/bin/jarn-verify
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh

# สร้างโปรเจคใหม่แบบคลีน (ได้ AGENTS.md ที่ประกาศ agents-dependencies โดยไม่มีโฟลเดอร์ .agents/ ของ Jarn)
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --init <target-project-dir> --mode safe

# ย้ายโปรเจคเก่าที่เคยลง .agents/ แบบ Local ให้มาใช้แบบ Global (ลบเฉพาะไฟล์ Jarn เหลือไฟล์ custom ของโปรเจคไว้)
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- --clean .
```
- **หมายเหตุสำหรับ Gemini App Tasks:** ต้องติดตั้งสกิลกลาง [`agents-preflight`](agents-preflight/SKILL.md) ไว้ในบัญชี Cloud ของ Gemini App **1 ครั้ง** (เพื่อให้อ่าน `AGENTS.md` และตรวจ `$HOME/.jarn/VERSION` บนเครื่องจริงทุกครั้งที่เปิดโฟลเดอร์) โดย Copy-Paste ข้อความนี้ลงในแชท Gemini App ได้เลย (ไม่ต้อง clone repo):
```text
Fetch the file docs/howto/agents-preflight/SKILL.md from GitHub repo noyzilla/jarn (main branch) and set up "agents-preflight" in Gemini Skills (update if it already exists, and ensure it is enabled). Verify the saved skill content matches the source file.
```

- **2) ทางเลือกติดตั้งในโปรเจคหรืออัปเกรดโปรเจคเก่าจาก v1 -> v2 (โหมด `-l` / `--local`):**
```sh
# ดึงเวอร์ชันล่าสุดจาก GitHub Releases ลง .agents/ ของโปรเจคปัจจุบัน (เช่น ทีมหรือ Cloud VM)
curl -fsSL https://raw.githubusercontent.com/noyzilla/jarn/main/install.sh | sh -s -- -l
```
- ทันทีที่รันจบ สคริปต์จะล้างไฟล์กฎ v1 เดิมทิ้ง วาง `.agents/` ตัวใหม่ และพ่นบล็อก **`[AI NEXT STEP]`** สั่งให้ AI รันสกิล `jarn-framework-update` อัตโนมัติ (แตก Branch `chore/jarn-v2-upgrade` หนี `main` -> ดึงคำสั่งเทสต์เดิมและสังเคราะห์ `Subsystem Ownership Registry` ลง `AGENTS.md` -> ย้ายกฎที่มีค่าจาก `REVIEW.md`/`DESIGN.md` ก่อนลบไฟล์ตัวอย่างเปล่า -> ซ่อมลิงก์ตายในเอกสาร/Shims -> ย้าย `.scratch/*/issues/` เป็น `packets/` -> หยุดเสนอแผนให้กด `,,p` หรือ `,,a`)

- **คำสั่งล้าง Global Skills / Bundle (เมื่อต้องการถอดออกจากเครื่อง):**
```sh
rm -rf ~/.jarn ~/.local/bin/jarn-verify ~/.gemini/config/rules/jarn-* ~/.gemini/config/skills/jarn-* ~/.gemini/skills/jarn-* ~/.gemini/users/*/.jarn ~/.claude/skills/jarn-* ~/.cursor/skills/jarn-*
```

## Verification & Health Check
ตรวจความสมบูรณ์ของกฎ ขนาดไฟล์ L0/L2 ความสะอาดของ Git diff และไวยากรณ์สคริปต์ทั้งหมดด้วยคำสั่งมาตรฐาน (ต้องได้ Exit Code `0`):
```sh
sh .agents/scripts/jarn-verify.sh --mode safe --check-sizes --cmd "sh -n install.sh .agents/scripts/jarn-verify.sh"
```
