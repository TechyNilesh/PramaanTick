<p align="center"><img src="docs/img/icon.svg" width="120" alt="PramaanTick icon"></p>
<h1 align="center">PramaanTick · प्रमाणटिक</h1>
<p align="center"><b>Unlock & verify e-Aadhaar PDFs, on your own computer.</b><br>Free and open source, for Mac, Windows and Linux.</p>
<p align="center">
  <a href="https://nileshverma.com/PramaanTick/">Website</a> ·
  <a href="https://nileshverma.com/PramaanTick/hi/">हिन्दी</a> ·
  <a href="https://github.com/TechyNilesh/PramaanTick/releases/latest">Download</a>
</p>

> Independent app. Not affiliated with, or endorsed by, UIDAI or the Government of India.

![PramaanTick showing five passed checks and a preview with a green tick](docs/img/verified.webp)

<p align="center"><sub>The document in these pictures is a made-up sample.</sub></p>

## What it does

- **Opens the PDF without password trouble.** Type the name and date of birth, and it makes the password by UIDAI's rule. You can also type the password yourself.
- **Checks the digital signature** and shows each check in plain words.
- **Shows a preview** of the exact copy you are about to save.
- **Saves copies:** one without the password, and a *verified display copy* with a green tick that shows in any PDF app and on paper.
- **Works in English and Hindi.**

## Download

| System | File | First time you open it |
|---|---|---|
| macOS (Apple silicon and Intel) | [PramaanTick-macOS.dmg](https://github.com/TechyNilesh/PramaanTick/releases/latest/download/PramaanTick-macOS.dmg) | Open it once, then **System Settings → Privacy & Security → Open Anyway** |
| Windows 10 and 11 | [PramaanTick-Windows.exe](https://github.com/TechyNilesh/PramaanTick/releases/latest/download/PramaanTick-Windows.exe) | **More info → Run anyway** |
| Ubuntu 22.04, Debian 12 or newer | [.deb](https://github.com/TechyNilesh/PramaanTick/releases/latest/download/PramaanTick-Linux-amd64.deb) | `sudo apt install ./PramaanTick-Linux-amd64.deb` |
| Other Linux (needs GTK 3 and WebKitGTK 4.1) | [.tar.gz](https://github.com/TechyNilesh/PramaanTick/releases/latest/download/PramaanTick-Linux-amd64.tar.gz) | Unpack and run `PramaanTick`. For Hindi, install a Devanagari font such as Noto Sans Devanagari |

The systems warn you because the app is not signed with a paid developer certificate. `SHA256SUMS.txt` in each release lists the checksums.

## How to use it

1. **Add** the e-Aadhaar PDF, exactly as downloaded from UIDAI.
2. **Type the name and date of birth**, then click **Unlock and verify**.
3. **Save** the copy you need.

| 1. Add | 2. Unlock and verify | हिन्दी में |
|---|---|---|
| ![First screen](docs/img/add.webp) | ![Name and date of birth](docs/img/unlock.webp) | ![Result screen in Hindi](docs/img/verified-hi.webp) |

### The e-Aadhaar PDF password

The first 4 letters of the name in capitals, then the year of birth. Suresh Kumar, born in 1990: `SURE1990`.

## What is checked

1. The signature covers the whole file.
2. The file is unchanged since it was signed.
3. The signer's certificate traces back to the CCA India 2022 root, which is built into the app.
4. The signer is UIDAI.
5. The certificates are not revoked (needs internet, and can be turned off).

If check 1 to 4 fails, or a certificate is revoked, no display copy is made. If revocation cannot be checked, the copy says so.

## Privacy

Your file, name, date of birth and password never leave your computer, and the password is not stored. The only internet use is downloading the public revocation lists named in the certificates.

## Good to know

- **Keep the original file.** Only the original carries the digital signature. The tick on a display copy is a picture, and the copy says it is a display copy.
- Saved copies open without a password. Share them with care.
- A valid signature shows the document is genuine. It does not show whether the Aadhaar is active today; use UIDAI's own site for that.
- A printed or re-saved PDF has no signature to check. Files signed under an older root are not recognised either. Download a new e-Aadhaar.

## Command line

```sh
PramaanTick check -name "Suresh Kumar" -dob 1990 -display out.pdf eAadhaar.pdf
PramaanTick help
```

## Build from source

You need Go and the [Wails](https://wails.io) CLI v2.17.5.

```sh
go test ./...
wails build                          # macOS or Windows
wails build -tags webkit2_41         # Linux
python3 tools/site.py                # the website in docs/
```

If the linker on a Mac reports "unknown architecture", point it at Xcode's SDK first: `export SDKROOT=/Applications/Xcode.app/Contents/Developer/Platforms/MacOSX.platform/Developer/SDKs/MacOSX.sdk`

## Contributing

Issues and pull requests are welcome. **Never attach a real Aadhaar** or its details to an issue or a pull request. The tests use made-up certificates and PDFs, and `.gitignore` blocks PDFs.

## License

[MIT](LICENSE). The preview uses [PDF.js](https://mozilla.github.io/pdf.js/) by Mozilla, under the Apache 2.0 license (`frontend/dist/pdfjs/LICENSE`).

Made by [Nilesh Verma](https://nileshverma.com/).
