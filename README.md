# maidata

A terminal (TUI) tool to batch-manage a personal **maimai** chart library.

maimai charts are stored as `maidata.txt` files (the [simai](https://w.atwiki.jp/simai/) format). This tool runs bulk operations over a whole folder of charts — filtering by level, stripping difficulties, cleaning metadata, packing/unpacking `.adx` archives, and validating — so the collection can be curated without editing each song by hand.

## Usage

```sh
go run ./cmd/maidata
```

The tool works on the `charts/` folder. Use `-charts <folder>` to choose another one and `-min-level 13+` to change the suggested level.

Settings can also go in a `.env` file (see `.env.example`):

| Setting             | Purpose                                             |
| ------------------- | --------------------------------------------------- |
| `MAIDATA_CHART_DIR` | Charts folder to use instead of `charts/`           |
| `GDRIVE_API_KEY`    | Google Drive API key, needed only for downloads     |
| `GDRIVE_FOLDER_ID`  | Drive folder suggested when you download            |

## Layout

```
charts/                     # the chart library, grouped by game version
  01. maimai/
    <Song Name>/
      maidata.txt           # chart data (simai)
      track.mp3             # audio
      bg.jpg                # jacket / background
      (track.mp4)           # optional background video
  ...
  output/                   # packs made by Convert to .adx
cmd/maidata/                # entry point
internal/tui/               # menu, forms, file picker, progress screen
internal/catalog/           # describes each menu operation
internal/ops/               # does the work, as steps run in order
internal/chart/             # maidata.txt parser
internal/archive/           # .adx and .zip files
internal/library/           # finds the songs
internal/drive/             # Google Drive client
internal/zetaraku/          # level constants client
internal/config/            # flags and settings
```

Each song folder holds one `maidata.txt` plus its assets. There are ~1300 charts spanning every version from the original _maimai_ through _CiRCLE_.

## Operations

The TUI is a menu of batch operations over the `charts/` library:

| Operation            | What it does                                                                                                                   |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------ |
| **Add new songs**    | Download only the songs you do not have yet, clean them, and add them to the library and its packs (see below).                |
| **Download**         | List a Google Drive folder's contents and pick which `.adx` / `.zip` packs to download.                                        |
| **Filter songs**     | Delete whole song folders whose level is below a chosen minimum.                                                               |
| **Strip diff slots** | Within each song, drop individual difficulty slots (`&lv_N` / `&inote_N` / `&des_N`) below a chosen level, keeping the folder. |
| **Remove demo seek** | Strip the `&demo_seek` / `&demo_len` preview markers from `maidata.txt`.                                                       |
| **Add constants**    | Fetch internal level constants from zetaraku's data and prepend them to the `&artist` field, e.g. `Hiro` → `[14.2] Hiro`.      |
| **Extract maidata**  | Unpack `.adx` archives into plain chart folders (see below).                                                                   |
| **Convert to .adx**  | Pack each version folder into `charts/output/`. Existing packs are kept.                                                                             |
| **Delete .mp4**      | Remove `.mp4` background-video files from folders.                                                                             |
| **Validate maidata** | Check that `maidata.txt` files are well-formed and parseable.                                                                  |
| **Browse / list**    | View the charts in the TUI list.                                                                                               |

## Adding new songs

**Add new songs** reads a Google Drive folder that holds version folders with song folders inside. It needs `GDRIVE_API_KEY`.

1. Choose **auto** to check every version, or **manual** to pick versions.
2. Choose the cleaning options. All are ticked at the start.
3. Read what the check found, then press `y` to download. Nothing is downloaded before that, except `maidata.txt` files to read their levels.

Each version is finished before the next one starts:

- Songs you already have are never changed. A song you deleted comes back if it meets the level.
- Utage songs, whose only level is in slot 7, are never added. Ones you already have stay.
- A song is added only when all its files have arrived. Failed songs are listed and tried again next time.
- If Google blocks downloads for a while, the tool stops. Songs that already arrived are added. Try again in a few hours.
- If a version exists only as a pack in `charts/output/`, the pack is extracted first.
- The old pack is replaced only when the new one is complete.
- Downloads wait in `charts/.incoming/`, which is cleared after each version.

## Workflow

The end goal is a pipeline that takes a freshly downloaded pack and produces a cleaned, high-level-only chart set. Steps run in order (threshold is an example — `14` here):

1. **Download** — list a Google Drive folder, pick which `.adx` / `.zip` packs you want, download them. _(needs `GDRIVE_API_KEY`; folder must be shared "anyone with link")_
2. **Unzip** — rename `.adx` → `.zip` if needed, then extract.
3. **Filter songs** — delete songs whose level is below `14`.
4. **Delete .mp4** — drop background-video files.
5. **Remove demo seek** — strip `&demo_seek` / `&demo_len`.
6. **Strip diff slots** — remove difficulties below `14`.
7. **Add constants** — prepend the internal level to `&artist`.

Each step maps to a menu operation above; the pipeline just chains them.

**Clean maidata** runs steps 3 to 7 in one go.

### Safety

- Operations that delete something ask for confirmation first.
- A song with a level the tool cannot read, such as `宴`, is never deleted. It is reported instead.
- Downloading skips a pack when a file with the same name is already in the charts folder.
- Extracting skips a pack when its folder already exists, so cleaned songs are not overwritten.
- `esc` cancels a running operation after the current item.

## maidata.txt format

simai stores everything as `&key=value` lines:

```
&title=Beat Of Mind
&artist=Hiro「Crackin'DJ」
&wholebpm=140
&demo_seek=1
&demo_len=19
&lv_1=4
&lv_2=6
&lv_3=9
&lv_4=12+
&lv_5=12
&des_4=譜面-100号        # chart author, per difficulty slot
&inote_1=(140.0){1},,... # the note chart, per difficulty slot
```

A song can have several difficulty **slots** (`_1` … `_5`+). Each slot has its own level (`&lv_N`), author (`&des_N`), and note data (`&inote_N`).

### Display level vs. internal constant

A slot's `&lv_N` is the **display level** shown in-game: `1`–`15`, with an optional `+`. The actual game-internal value is a **decimal constant**:

- `12.0`–`12.5` → shown as `12`
- `12.6`–`12.9` → shown as `12+`

zetaraku publishes these decimal constants; the **Add constants** operation pulls them in. (Note: comparing levels for the filter/strip operations needs numeric handling — `"12+"` and `"9"` don't compare correctly as plain strings.)

## .adx packs

`.adx` is just a **zip archive** of a chart pack. To open one by hand you rename `.adx` → `.zip` and extract it; the **Extract maidata** operation automates that, and **Convert to .adx** does the reverse. New packs are downloaded as `.adx` and unpacked into `charts/` for processing.

## References

- Chart packs (Google Drive): <https://drive.google.com/drive/folders/1NiZ9rL19qKLqt0uNcP5tIqc0fUrksAPs>
- `.adx` downloads (Google Drive): <https://drive.google.com/drive/folders/1GXI872nfv4M-PVOlKQfusD0WaFXZInQn>
- maimai song data (level constants): <https://dp4p6x0xfi5o9.cloudfront.net/maimai/data.json>
- zetaraku arcade-songs: <https://arcade-songs.zetaraku.dev/maimai/>
