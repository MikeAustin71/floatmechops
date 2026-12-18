[TOC]



# JetBrains - Line Endings and UTF8



### [See Git_Attributes_Line_Endings](D:\Programming\Git\Git_Attributes_Line_Endings)



### Quick Notes

- **Save `AGENTS.md` itself as UTF-8 (no BOM) with LF (`\n`)**, matching your `*.md text eol=lf` policy in `.gitattributes`.
- All existing skill routing and trigger names were left untouched (only the stray leading space before the final `python-operations` line and minor trailing spaces were tidied up).



# Hydrogen Question No. 5 - Explain ***BOM*** and ***UTF-8*** Issues

1. What does "no BOM": mean?
2. How can I save AGENTS.md in UTF-8? Do I need to use NotePad or Zed Editor?

# Hydrogen Response No. 5

### 1. What Does "no BOM" Mean?

**BOM** stands for **Byte Order Mark**. It is an invisible Unicode marker character (`U+FEFF`) placed at the very first byte of a file to signal the file's text encoding.

- In **UTF-16**, a BOM helps software tell little-endian from big-endian byte order.
- In **UTF-8**, there is no byte-order ambiguity because text is stored as a stream of single bytes—so a BOM is unnecessary. When present in a UTF-8 file, it adds **three invisible bytes (`EF BB BF`)** to the very start of the file.

#### Why "UTF-8 (no BOM)" matters for Go, Git, and config files

Because those three `EF BB BF` bytes are invisible in most editors, they silently break tools that expect plain text at byte 0:

- **`.gitattributes` / `.editorconfig`:** Parsers may read `EF BB BF` as part of the first line, causing the first rule or section to fail silently.
- **Go source files (`.go`):** Compilers and formatters can reject the hidden `\ufeff` character at the start of line 1 (`package main`), and Git diffs look confusing because nothing appears visually wrong.
- **Scripts (`.sh`, `.py`):** A shebang (`#!/usr/bin/env ...`) stops working if `EF BB BF` precedes `#`.

Using **UTF-8 (no BOM)**—sometimes simply labeled **`UTF-8`**—avoids all of these issues.

---

### 2. How to Save `AGENTS.md` in UTF-8 (No BOM)

**You do NOT need Notepad or Zed Editor.** You can do this directly inside your **JetBrains Editor** (which is the best option because it also enforces LF line endings automatically via your `.editorconfig`).

#### Option A — Using Your JetBrains Editor (Recommended)

1. **Set JetBrains' Windows default so it never adds a BOM to new UTF-8 files:**
   - Open **Settings (`Ctrl+Alt+S`) $\rightarrow$ Editor $\rightarrow$ File Encodings**.
   - Set **Global Encoding** to **`UTF-8`**.
   - Set **Project Encoding** to **`UTF-8`**.
   - Set **Create UTF-8 files** to **`with NO BOM`** *(important on Windows, where JetBrains can default to `with BOM under Windows, with no BOM otherwise`)*.
2. **Create or open `AGENTS.md` in JetBrains and check the bottom-right status bar:**
   - Confirm the status bar shows **`UTF-8`** and **`LF`**.
   - If you ever open a file that *does* have a BOM, click **`UTF-8`** on the bottom-right status bar (or right-click the file in the Project tree) and choose **Remove BOM**.

*(Once `.editorconfig` with `charset = utf-8` and `end_of_line = lf` is in the repository root, JetBrains enforces both automatically on files in the project.)*

#### About Notepad and Zed (If You Ever Use Them)

- **Windows 11 Notepad:** Modern Windows 11 Notepad saves as **UTF-8 (no BOM)** by default (`UTF-8 with BOM` is a separate option in **File $\rightarrow$ Save as $\rightarrow$ Encoding**). However, **Notepad does not read `.editorconfig`** and defaults to Windows **CRLF (`\r\n`)** line endings on new files, so JetBrains is a better choice here.
- **Zed Editor:** Zed defaults to **UTF-8 without BOM** and **LF (`\n`)**, so it works cleanly too—there is just no need to install or switch to it when JetBrains already handles everything natively.

#### Quick 2-Second Check in PowerShell

To verify `AGENTS.md` (or `.gitattributes` / `.editorconfig`) has **no BOM** and uses **LF**, run in your terminal:

```powershell
Format-Hex .\AGENTS.md | Select-Object -First 1
```

- **No BOM:** The first hex bytes start with `3C` (the `<` in `<!-- AGENTS.md...`), **not** `EF BB BF`.
- **Has BOM:** The first three hex bytes are `EF BB BF`.

## Resources

- [1jetbrains.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQHGgawrigVyxOnqw1rITKLuEFiUVjD9o-Rx41WKXiAPfx6S4xwb8j7Ixg0_7AVSqUb995oxn3z7xByERLKEAQS0UM1zeuC4dIEaHi_PzwTq-pFTXKCpoyNDwQKEtHRt25fpGkrgJs5y)
- [2github.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQFqY9ZumlFfQqvq5p1b99WEZMiB6WcRg7kgvMcoa-Ulb6GpEPSqyUQ4baiOZE3UknubNIaWVW627XWOEP5TF1gjYJC5I29dMKl84medJdstpMWXKYc9sLLUhIhShyHUiq-z0tvLPAOFdVDVoE2SkA%3D%3D)
- [3textfilegenerator.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQFygrGEoujk3rhNZTCZC0BzFUeaMC_LMKjbyfkrhreOdWBU8mDKNr6wbxAGrcO2NtLxt49at5kOpTvPAwFcH9Ors-fz8XN6-Bg-fbr9sC1XrXVqI0VZxMmZNE1YUPdjQzdB-4MTvWLEzmcIxM181oWl4YuUn1S2vqmfIw%3D%3D)
- [4dotkernel.org](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQGi5xVD2lcBj8uG5gb7OAMYmvkWyeSvrQYuN2fDSMwXHq4M7uaQa6nX1PnwFjC4a2AeU56sdMGYiaxhnAJJhixfbBzlBk5WgRX57sdydXsdQ2lvHqMRylL5v9awNYn310OC61NvEctm_kDTstL11NwDk3Q6LBE4)
- [5aday.fun](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQEfko_Kef8sQ-fYm1c4Yy4hlpoeDUx_jYBeuqwpyY5kKn6p11-eBbbNzhA4t3M9ME77cJBloXKTCPupzwFoBwGDvY11xIFwVlHM0D8-O_UDhHV_7GD-XkQUoIIBjBfu6av3SqxjTaSoweD3XrYakwx2g-1W7ynFeR_ZxKs--L8nsHROZa52oVWZdyJcLchPGRcMKwr0jqPtL0ssAuFABm_wSD9OEKEkYjX3bUXqe-SdMpnwF7GtBRa44torpPupGtD4WQU24tx8E3PFD2XMoz-sk7YChLeOmN5r7UY5dgXVREb0UHIt3a8x)
- [651cto.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQFcAtoq_qKT6tn8fiBnTSa5Whz87CZBSCKR6vCWA7Z3b0Bk-9tYzPWCYoRJb_Km7M8ec3xHc4X2yGS-f9F6DISsabu4cQEiXDQ2HeDcFXzJnLoIc4goi3E50whzozNpzw%3D%3D)
- [7stackoverflow.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQHskIPFb6hz-Yh7K95zdeFumzjq0Lnj6rleb88WfQ2TmtbTx05ep4aEyP5p2VE9QbckL5NPdB4iT0lQRW9tdMHTATWNOMMONUzrfohfomAziCSe-7nkvVIoAesjoMB6nakoob6UKzW4g5RHYHdoTKCBYy9Y099TbcHO478mGqDOwtRd-2AY58Jy)
- [8jetbrains.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQHvXoNPRGVIC8HqC91ooQaUjcGi2iXpAArLcN4fcEsVGzv-i5GUiMtPsRtNwmPdgqfRrEnAaXh0G0vJEEJqo6qM1k9KmTd2SJ-G4WjiTroZ6ovUYzu0erfa9XlU6fZLh8_FMsrV_oVhO9yB1Qycsql32Z6x3wbqGFIe2lMRnePIjoiETGrRUK6S1qP4iPYVDJmah-5mN4esJBGJpYAEkDTGUux0od2iffNjzxhBNX7vXRdjL6rbqYkfdjygfmc-qcS5gXljgwqRdo9q2v6fGS27-6LwDchY6todIdOikussjIN1Hg%3D%3D)
- [9stackoverflow.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQEyaJzFEOB3MyxeftObKlWILfySWAqpuYRuLZuTEMQcHY6U09UlN-YjzjDyzMcs7shNPUt6-Ypbr-kvuiZlqSwVk5Gs3PqLy5KVOVCu_R3Cyr2WO7ZAZttvXwjX-_mj4Zl9TICn3a0NGRVXAX0p-UhxyzugOK2oKTZ2XgIQ0XfKkgJ0dy_JgHVs)
- [10windowsforum.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQGtVfQcfHTyhAwGBgCThcCgSyqDM20I9JxmWpMH_gzV75Cdgsysu4ZA7ii6-LjEPO-ywJzQW1PmcLJAu5rpscHxvAVkIg_qDmz6FJJlkJ51obWeogLaYy4Rw-P2sDVx4CwFCvp7Fdc-iD0deJPq2pToTLahA7QcZm1zHaM63C45rLDB5hRR-zqjqQ99m92WiWbkCcsc5MGSJ8ONEWAuoM1seLsJTPvMDg%3D%3D)
- [11thewindowsclub.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQFLdfo0Tyh9EkYjjYW0JD2-nbMnVIs_NyAFrdESRyDGNvGG5rs0bGq9PQTcH1LuViVTsBw7qY9Q2wFNw_uRXTLmOJ6y9IM4bQ3t_NWQvq5kxteRURQwZkT6r1SgELNWM_44jjR_wc0jtYuY3b3BZ5coE6zkFo-jdwUgzbYmXb-SsVi7ewqNnenZXuuF3sVe9cxls6p-jKs-Bj6u)
- [12zed.dev](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQEJY17SNl0My0okr3V7wBl3shYQXyWirJNs939rUn1F_Kkaeuqn_DvxRjny60E6k6D9tF3RO4kSwWpK8sXs5gj8ku9cezXA30dxgdWB9follLB3avWFdZYDDUsOZpE-ElxO)
- [13zed.dev](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQEMrrvRiR9YS8Moy9AmVltZFEiTBZlcXJmhB1WEPf0g3yZbMomkJlyQzOlia3ZyGlnE7hWuhVTsgbqhuwUJ0EpzykA0NTIUYnTwGtnV5dE6gmpB_KirLGwySBkd3_3UeJ-FwvAy37SaLomz5mpesPy6)
- [14github.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQHgKMDIseKXbB5rDFaS0pbQYqfVPWrhKpGkC41cdSFQ4KYs6JmV2oPoPFTakHdl7JScyAmLG1GXStk4VYtmJSFLeWNC76kb_yNwWWlS2BwkUuMrBnWiHISk1oCIo2-CIT9tC3XyNaGqgg%3D%3D)



## Search Suggestions

### **JetBrains Create UTF-8 files: with NO BOM** 

In JetBrains IDEs (such as GoLand, PyCharm, IntelliJ IDEA, and Rider), the **Create UTF-8 files: with NO BOM** setting controls whether newly created UTF-8 files include a Byte Order Mark (`EF BB BF`) at the start of the file. [[1](https://www.jetbrains.com/help/rider/Settings_File_Encodings.html), [2](https://www.jetbrains.com/help/idea/settings-file-encodings.html), [3](https://youtrack.jetbrains.com/projects/YTDB/articles/SUPPORT-A-3222/Rider-doesnt-change-encoding-for-files)]

Setting this to **with NO BOM** is strongly recommended for cross-platform compatibility, as tools like `gofmt`, compilers, and shell interpreters can fail or misread the invisible BOM character. [[1](https://www.jetbrains.com/help/idea/settings-file-encodings.html), [2](https://youtrack.jetbrains.com/projects/IDEA/issues/IDEA-391763/New-Java-class-creation-via-IDE-includes-UTF-8-BOM-by-default-causing-compiler-error-illegal-character-ufeff), [3](https://stackoverflow.com/questions/17151830/android-studio-writing-boms-to-utf-8-file)]

How to Configure It

1. Open Settings (`Ctrl+Alt+S`).
2. Navigate to **Editor | File Encodings**.
3. Set **Global Encoding** and **Project Encoding** to `UTF-8`.
4. In the **Create UTF-8 files** dropdown at the bottom, select **with NO BOM** (or **without BOM**, depending on the IDE version).
5. Click **OK** to save. [[1](https://www.jetbrains.com/help/idea/encoding.html), [2](https://www.jetbrains.com/help/rider/Settings_File_Encodings.html), [3](https://www.jetbrains.com/help/idea/settings-file-encodings.html), [4](https://www.jetbrains.com/help/rider/Encoding.html), [5](https://youtrack.jetbrains.com/projects/YTDB/articles/SUPPORT-A-3222/Rider-doesnt-change-encoding-for-files)]

*(Note: On Windows, some JetBrains IDEs—such as Rider—default to "with BOM under Windows, with no BOM otherwise", so explicitly changing this prevents Windows-created files from introducing BOM issues into Git repositories.)* [[1](https://youtrack.jetbrains.com/projects/IDEA/issues/IDEA-391763/New-Java-class-creation-via-IDE-includes-UTF-8-BOM-by-default-causing-compiler-error-illegal-character-ufeff), [2](https://www.jetbrains.com/help/rider/Settings_File_Encodings.html), [3](https://youtrack.jetbrains.com/projects/YTDB/articles/SUPPORT-A-3222/Rider-doesnt-change-encoding-for-files)]

How to Strip BOM from Existing Files

Changing the setting only affects **new** files; it does not modify existing ones. To strip the BOM from files already in your project: [[1](https://youtrack.jetbrains.com/projects/YTDB/articles/SUPPORT-A-3222/Rider-doesnt-change-encoding-for-files)]

1. In the **Project** tool window, select the specific file(s) or your root project folder.
2. In the top menu, go to **File | File Properties | Remove BOM** (or right-click the file in the Project tree and choose **Remove BOM**). [[1](https://www.jetbrains.com/help/idea/settings-file-encodings.html), [2](https://stackoverflow.com/questions/17151830/android-studio-writing-boms-to-utf-8-file)]

You can verify a file's status at any time in the bottom-right status bar—it will display `UTF-8` (without BOM) rather than `UTF-8 BOM`. [[1](https://www.jetbrains.com/help/rider/Encoding.html), [2](https://www.jetbrains.com/help/idea/encoding.html)]

Enforcing Across All Future Projects

To prevent new projects from reverting to default Windows encoding behaviors:

- Go to **File | New Projects Setup | Settings for New Projects...**
- Navigate to **Editor | File Encodings** and set **Create UTF-8 files** to **with NO BOM**.
- Are you trying to **remove an existing BOM** from specific files, or are you looking to **enforce no-BOM rules** via an `.editorconfig` file across your repositories?



# Hydrogen Question No 6 - JetBrains Conflicting Editor Settings

My JetBrains Editor Settings/Editor/Code Style/Go sets Tabs= Use Tab Character, Tab Size=2 and indents = 2.  My .editorconfig sets
 [*.go]
indent_style = tab
indent_size = 4
tab_width = 4

Will this cause a conflict or problem? Do I need to set JetBrains Editor Settings/Editor/Code Style/Go sets Tabs= Use Tab Character, Tab Size=4 and indents = 4 ?

# Hydrogen Response No 6

### Short Answer

**No, this will not cause a conflict or break `gofmt`.** You do **not** have to change your JetBrains Go settings unless you want repositories *without* `.editorconfig` to match the ones *with* it.

Here is how JetBrains handles the interaction and what to choose based on your visual preference.

---

### 1. Why There Is No Conflict

1. **`.editorconfig` takes precedence over JetBrains Code Style:**
   With JetBrains' bundled EditorConfig support enabled, rules in `.editorconfig` automatically **override** the matching settings in **Settings $\rightarrow$ Editor $\rightarrow$ Code Style $\rightarrow$ Go** for files inside that repository.
   - In any open `.go` file, the **Indentation** widget in the bottom-right status bar will show the `.editorconfig` icon and **`4 spaces / Tab`** (`tab_width = 4`) rather than `2`.
   - If you open **Settings $\rightarrow$ Editor $\rightarrow$ Code Style $\rightarrow$ Go**, JetBrains displays a banner noting that **EditorConfig** is overriding the scheme.

2. **`gofmt` only cares about actual `\t` characters—not visual width:**
   Because **both** your JetBrains Go settings (`Use tab character`) and your `.editorconfig` (`indent_style = tab`) specify tabs—and `indent_size` equals `tab_width` (`2 == 2` or `4 == 4`)—JetBrains writes literal **`\t` (tab)** bytes to disk in either case.
   Whether an editor renders each `\t` visually as 2 columns wide or 4 columns wide has **zero effect** on the file contents or on `gofmt`.

---

### 2. Should You Change JetBrains to `4` (or Change `.editorconfig` to `2`)?

It depends purely on how wide you prefer tabs to *look* on screen:

- **Option A — You want 4-column visual tabs (JetBrains Go default):**

  - Keep `.editorconfig` at `indent_size = 4` and `tab_width = 4`.
  - You don't *have* to touch JetBrains settings for repos that have `.editorconfig`, though setting **Tab size = `4`**, **Indent = `4`**, and **Continuation indent = `4`** in **Settings $\rightarrow$ Editor $\rightarrow$ Code Style $\rightarrow$ Go** (which are JetBrains' Go defaults) ensures repos *without* `.editorconfig` behave the same way.

- **Option B — You intentionally chose `2` because you prefer narrower 2-column visual tabs:**

  - Leave JetBrains at **Use tab character**, **Tab size = `2`**, **Indent = `2`**.

  - Update `.editorconfig` for `[*.go]` and `[{go.mod,go.sum}]` to match:

    ```ini
    [*.go]
    indent_style = tab
    indent_size = 2
    tab_width = 2
    ```

  - This keeps your preferred 2-column visual appearance while still writing standard `\t` characters to disk for `gofmt`.

*(Note: Keep **Smart tabs** unchecked in **Code Style $\rightarrow$ Go** [the default] so JetBrains does not mix tabs and spaces on aligned lines—let `gofmt -w` handle Go alignment.)*

- [1jetbrains.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQFaqGNjaAgk0oBIJVskGJl8voAA2Kjc0phjga-97-nRJpHkGNyKRdcAKsLPBWd5FVpI_YojjfLBONQyjbZEL1jNU2In81NxuE-QSMr4sy2qvsTmFzPJmN0Va28uUnNjDnkHSTs9vCDnkAE%3D)
- [2jetbrains.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQHA76rxAZgYE_pWD6-rrssfo4twbZztJD2IomkziOxFgfhBMkQY424mG24sUr-Yt8H3MI7J6FzomP92Zu2KAJpii9F5q_gnj0Ukb06UkN8Yuovx2uRaOuLnnY0so9jcIN8LMLpcolELVWPYFxv18aJ_CqF2lNJij9TGVuZwgfDepFcL-tjKqFaBTXC11RgpN3UcjfqBPjy6uVNhZV1FdAO105ImMZNT828kyLzAnPsou_giL1AuEKMpLX4ci0s%3D)
- [3jetbrains.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQFx9haVpNNPmAd4EngaiOyS326YckDzPpi8M3_5EFPBsIzM9-73Ph6qKxS0_4JEbZCMqFzOreaVeLRcn6do8mEcPnXWvkLek1Bv9EKwetxTPBcZCckfwyTISo3QFYpZuRWheNrmVRa1Hw%3D%3D)
- [4jetbrains.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQE7YbOO-uE6Nivga85IDoRTTyfEf2TY5ZugzOIkYHgKro93jUUUd4zjRGq-s8wY3ZiaqCBH-IDt2tsUomV75Co75FE-5a03IgkclOgnD0hP2C0cwiTZyHaTmEpcZ8ut0JKATV9U8EKKz5G4)
- [5jetbrains.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQHiTZJ1SUzUL7NecBpExEoM-w-suyNjzF8ZINSmnw5MIdFyEHPeeBoC6azB0WrSs2tlntgAkCLREZgxS53ppvzdpGBD49WVHaWIvlnkBM7GlZiI0rAt0VhqOeo9Ow7EOt4pTfclgYj7qQq1fiI%3D)
- [6jetbrains.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQE3udpqXKqF3Cxq1eDR34SW9vP0KGRQ1FTb_e-N3IfH7miHRn6WFtVcG1SAtUoZztZAZb1jhUCGXjUXu0eCO2plz-Tgiz4fz_hQ6M_n3P8cDgI6JZL0jUE1HQtt1VyVAJ_V3jE_PAer9QoH)



# Hydrogen Question No. 7 - Switch tabs and indents to "2" Won't Cause a Problem With **`gofmt`**?

Do you have a high confidence that switching **`.editorconfig`** **[*.go]**  and **[{go.mod,go.sum}]** settings `tab_width=2` and `indent_size=2` will NOT cause a problem with ***gofmt*** operations?



# Hydrogen Response No. 7

**Yes — I have very high confidence (virtually 100%) that setting `indent_style = tab`, `indent_size = 2`, and `tab_width = 2` in `.editorconfig` for `[*.go]` and `[{go.mod,go.sum}]` will NOT cause any problems with `gofmt`.**

Here are the exact technical reasons why:

### 1. `gofmt` Does Not Read `.editorconfig`

In Go's own source (`src/cmd/gofmt/gofmt.go` and `src/go/format/format.go`), `gofmt` uses fixed, hardcoded formatting rules (`printer.TabIndent | printer.UseSpaces`, internal `tabWidth = 8`).

- `gofmt` never reads `.editorconfig` or IDE settings.
- `gofmt` never touches `go.mod` or `go.sum` (`go mod tidy` / `go mod edit` formats `go.mod` with `\t` indents and LF independently).

### 2. `indent_size = 2` + `tab_width = 2` Still Produces Literal `\t` Characters

In EditorConfig:

- `indent_style = tab` tells the editor to indent with tab characters (`\t`).
- `tab_width = 2` only tells the editor how many screen columns wide to **display** each `\t` character.
- Because **`indent_size` (`2`) equals `tab_width` (`2`)**, one indent level equals exactly **one literal `\t` byte** (`2 / 2 = 1`), so JetBrains never falls back to inserting spaces.

> **The only rule you must never break:** Do **not** mismatch `indent_size` and `tab_width` when using `indent_style = tab` (for example, `indent_size = 2` with `tab_width = 4`), because editors then insert 2 spaces instead of a tab—which *would* trip `gofmt -l`. Keeping both equal (`2` and `2`, or `4` and `4`) guarantees literal `\t` bytes.

### 3. On Disk, the Bytes Are Identical

Whether your `.editorconfig` displays tabs as 2 columns, 4 columns, or 8 columns, the saved `.go` file contains the exact same `\t` characters for indentation. `gofmt` sees no difference.

---

### Two Minor Notes (Neither Breaks `gofmt`)

1. **Purely visual struct/table alignment:** `gofmt` indents lines with `\t` and aligns columns (such as struct field types/tags) with spaces (`' '`). In almost all code, changing `tab_width` to `2` shifts the entire block cleanly while preserving alignment. In rare cases where alignment spans mixed indentation depths, columns may look slightly shifted on screen at `tab_width = 2` (since `gofmt` assumes `8` when aligning)—this is strictly visual and does **not** trigger `gofmt -l .`.
2. **Pre-`gofmt` wrapped lines while typing:** When you wrap a long expression across lines while typing, JetBrains applies its editor indent until `gofmt -w` (or **Reformat Code** `Ctrl+Alt+L`) runs. Running `gofmt -w` afterward always yields canonical `gofmt` output.

### 10-Second Verification You Can Run Locally

After updating `.editorconfig` to `2` / `2`:

1. Open any `.go` file in JetBrains and confirm the bottom-right status bar shows **`.editorconfig`** + **`2 spaces / Tab`** + **`LF`**.

2. Add a small indented block (e.g., an `if` statement inside a function), save the file, and run:

   ```powershell
   gofmt -l .
   ```

   It should report **0 files**.

   ## Resources

   - [1go.dev](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQGmdkwD33Dz_B1Q8LS6fQ__zD_5m4vmIpHcBjY_WBhkItKuUau1YwO096EYZNCtOl6DqqejBY8yN30gq2J7w_SvCnLwBVgHU6qluLsccxJRwMtoRARDv5I_IXwe)
   - [2go.dev](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQFY87BUXf5LG4RTi-9nm9Mf-1_H7TNS64Rxy3vi2ZqIyNtDjGDJs-6aWCJx1--K8iP5KZGY_b-RkCmWI5HezU4X8aUo-TuV0jJ7NR6Togc757Vy0iUrt7dGRE_Uog%3D%3D)
   - [3binary-studio.com](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQFspA638U6zKwNZUx8Nbg4yZMiTzkA_ffuonME6jGUJTP3SViiv1McN8MIj2oBtNDC404ZA4rx7M4yt0nlqRCZsg1SNpKjAzeGpTCPSPNcanwfc0PGGJkD-Q5uQcLVxKzAx3W-r5h81sXbPAmR5DjRTPK2Wx-ZuELTvN8D5gc3nRBc4Vj9g7cLeWFpiNdUr)
   - [4dev.to](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQGuENWGujFBQfbqrw8Gz1-bt6ViztQlj0ipwx0yBPPgIDEQQU8uEefOnqq2fDP-MWJ_NdGl3RGU57gNL5MwtAyqI-jM0xnsXzmLz4iVoEm6L6_s7qqPMzbgvDPcPvJzqBX7IE7aZNqrjCX3l3Gv9ulqwhi5g1uAa6I3YfjtJXhCrmMNhl3XQmOnJliR)
   - [5golang.bg](https://www.google.com/url?sa=E&q=https%3A%2F%2Fvertexaisearch.cloud.google.com%2Fgrounding-api-redirect%2FAUZIYQFb_VnDEpdoTl4xmmtwx78JFp-SVlyKZwY-scZCk-6SsqQ0vnWwvyGkD1fvMZxzEMVcbvc0Bn62VVLE2pft1onyV3-UIgep_X0C2fHJ-UWx1imFGwdUJ6E%3D)



# ***.editorconfig*** From ***floatmechops***

```bash
# ===========================================================
# .editorconfig policy for floatmechops
# ===========================================================
# https://editorconfig.org
root = true

# Baseline defaults (aligned with .gitattributes)
[*]
charset = utf-8
end_of_line = lf
indent_style = space
indent_size = 4
insert_final_newline = true
trim_trailing_whitespace = true

# Go source and module files (aligned with gofmt)
[*.go]
indent_style = tab
indent_size = 2
tab_width = 2

[{go.mod,go.sum}]
indent_style = tab
indent_size = 2
tab_width = 2

# Makefiles require tabs
[Makefile]
indent_style = tab

# YAML and JSON
[*.{yml,yaml,json}]
indent_size = 2

# Markdown: preserve intentional trailing double-spaces
[*.md]
trim_trailing_whitespace = false

# Golden test fixtures: do not auto-modify whitespace/EOF on save
[**/testdata/**]
end_of_line = unset
trim_trailing_whitespace = unset
insert_final_newline = unset
```

