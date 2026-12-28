#!/usr/bin/env python3
"""Writes the website (docs/) in English and Hindi. Run: python3 tools/site.py"""
import html, json, pathlib

SITE = "https://nileshverma.com/PramaanTick/"
REPO = "https://github.com/TechyNilesh/PramaanTick"
DL = REPO + "/releases/latest/download/"
OUT = pathlib.Path(__file__).resolve().parent.parent / "docs"

EN = dict(
    lang="en", locale="en_IN", path="", root="", other="hi/", otherLang="hi", otherName="हिन्दी", app="PramaanTick",
    title="PramaanTick: Unlock & Verify e-Aadhaar PDF (Free App)",
    desc="Free, open-source app to open your password-protected e-Aadhaar PDF, check its digital signature and save a copy with a green tick. For Mac, Windows and Linux.",
    nav=[("how", "How it works"), ("password", "Password"), ("download", "Download"), ("faq", "Questions")],
    h1="Unlock and verify your e-Aadhaar PDF",
    lead="Forgot the PDF password? Seeing a yellow “Signature Not Verified”? PramaanTick opens your e-Aadhaar, checks its digital signature and saves a copy with a green tick, all on your own computer.",
    cta="Download free", src="View source on GitHub", facts=["Free and open source", "Your file is never uploaded", "English and Hindi"],
    shotAlt="PramaanTick showing five passed checks and a preview of a sample document with a green tick", shot="verified", caption="The document in these pictures is a made-up sample.",
    howH="How it works",
    how=[("Add your PDF", "Drag in the e-Aadhaar exactly as you downloaded it from UIDAI.", "add", "The first screen of PramaanTick, asking for the e-Aadhaar PDF"),
         ("Unlock and verify", "Type the name and date of birth. The app works out the password, opens the file and checks the signature.", "unlock", "The name and date of birth form in PramaanTick"),
         ("Save your copy", "Look at the preview, then save a copy with the green tick or a plain copy without the password.", "verified", "The result screen with the save buttons")],
    pwH="What is the e-Aadhaar PDF password?",
    pwP="It is the first 4 letters of your name in capitals, followed by your year of birth. Use the name exactly as printed on the Aadhaar. PramaanTick makes it for you.",
    pwHead=("Name", "Birth year", "Password"), pwRows=[("Suresh Kumar", "1990", "SURE1990"), ("Sai Kumar", "1990", "SAIK1990"), ("P. Kumar", "1990", "P.KU1990"), ("Ria", "1990", "RIA1990")],
    pwNote="Spaces are skipped, dots are kept, and short names are used whole.",
    chH="No tick without proof",
    chP="The green tick is added only after the signature has really been checked. An edited file gets a clear report and no tick.",
    checks=["The signature covers the whole file", "The file is unchanged since it was signed", "The certificate traces back to the Government of India root (CCA India 2022)", "The signer is UIDAI", "The certificates are not revoked (needs internet)"],
    prH="Private by design",
    prP="Your PDF, name, date of birth and password stay on your computer. The password is not stored. The app only downloads public lists of revoked certificates, and you can turn that off. The code is open, so anyone can check this.",
    dlH="Download PramaanTick", dlP="Free, with no sign-up.", dlBtn="Download",
    dl=[("Mac", "macOS on Apple silicon or Intel", [("PramaanTick-macOS.dmg", "Download .dmg")], "Drag the app to Applications and open it once. Then go to System Settings → Privacy & Security and click Open Anyway."),
        ("Windows", "Windows 10 or 11, 64-bit", [("PramaanTick-Windows.exe", "Download .exe")], "If Windows shows a blue warning, click More info, then Run anyway."),
        ("Linux", "Ubuntu 22.04, Debian 12 or newer, 64-bit", [("PramaanTick-Linux-amd64.deb", "Download .deb"), ("PramaanTick-Linux-amd64.tar.gz", "Download .tar.gz")], "Install the .deb with your software app, or run: sudo apt install ./PramaanTick-Linux-amd64.deb")],
    dlWhy="You see a warning the first time because the app is not signed with a paid developer certificate. The source code and every build are public on GitHub.",
    faqH="Common questions",
    faq=[("Why does my e-Aadhaar say “Signature Not Verified”?", "Usually nothing is wrong with the file. Most PDF apps do not check the signature, or do not know India's CCA root certificate, so they show a yellow question mark even on a genuine e-Aadhaar."),
         ("Is the copy with the green tick an official document?", "It is a display copy, and it says so at the bottom of the page. The tick shows that PramaanTick checked the original. The digital signature itself stays only in the original file, so always keep that too. Each office decides which one it accepts."),
         ("Does PramaanTick upload my Aadhaar?", "No. Everything happens on your computer. There is no server and no account."),
         ("Can it open an Aadhaar if I do not know the details?", "No. It uses only the name and date of birth you type, once. It does not guess passwords."),
         ("Why does it say the PDF has no digital signature?", "The file was probably printed, scanned or saved again, which removes the signature. Download a new copy from UIDAI's website, myaadhaar.uidai.gov.in, and use that."),
         ("Is this made by UIDAI?", "No. PramaanTick is an independent open-source project. It is not affiliated with or endorsed by UIDAI or the Government of India.")],
    foot="Independent open-source app. Not affiliated with or endorsed by UIDAI or the Government of India.", by="Made by", lic="MIT License", report="Report a problem", skip="Skip to content",
)

HI = dict(
    lang="hi", locale="hi_IN", path="hi/", root="../", other="../", otherLang="en", otherName="English", app="प्रमाणटिक",
    title="प्रमाणटिक: ई-आधार पीडीएफ खोलें और जाँचें (मुफ़्त ऐप)",
    desc="पासवर्ड वाला ई-आधार पीडीएफ खोलें, उसका डिजिटल हस्ताक्षर जाँचें और हरे टिक वाली कॉपी सेव करें। मुफ़्त और ओपन सोर्स ऐप, मैक, विंडोज़ और लिनक्स के लिए।",
    nav=[("how", "कैसे काम करता है"), ("password", "पासवर्ड"), ("download", "डाउनलोड"), ("faq", "सवाल")],
    h1="अपना ई-आधार पीडीएफ खोलें और जाँचें",
    lead="पीडीएफ का पासवर्ड याद नहीं? पीला निशान और “Signature Not Verified” दिख रहा है? प्रमाणटिक आपका ई-आधार खोलता है, डिजिटल हस्ताक्षर जाँचता है और हरे टिक वाली कॉपी सेव करता है। सब कुछ आपके अपने कंप्यूटर पर।",
    cta="मुफ़्त डाउनलोड करें", src="GitHub पर कोड देखें", facts=["मुफ़्त और ओपन सोर्स", "आपकी फ़ाइल कहीं अपलोड नहीं होती", "हिन्दी और अंग्रेज़ी में"],
    shotAlt="प्रमाणटिक में पाँच सफल जाँच और हरे टिक वाले नमूना दस्तावेज़ का प्रीव्यू", shot="verified-hi", caption="इन तस्वीरों में दिखाया गया दस्तावेज़ सिर्फ़ एक नमूना है।",
    howH="कैसे काम करता है",
    how=[("पीडीएफ जोड़ें", "UIDAI से डाउनलोड किया हुआ मूल ई-आधार ऐप में छोड़ें।", "add", "प्रमाणटिक की पहली स्क्रीन"),
         ("खोलें और जाँचें", "नाम और जन्म तिथि लिखें। ऐप पासवर्ड बनाकर फ़ाइल खोलता है और हस्ताक्षर जाँचता है।", "unlock", "नाम और जन्म तिथि भरने की स्क्रीन"),
         ("कॉपी सेव करें", "प्रीव्यू देखें, फिर हरे टिक वाली या बिना पासवर्ड की कॉपी सेव करें।", "verified-hi", "जाँच का नतीजा और सेव करने के बटन")],
    pwH="ई-आधार पीडीएफ का पासवर्ड क्या होता है?",
    pwP="आपके नाम के पहले 4 अक्षर अंग्रेज़ी के बड़े अक्षरों में, और उसके बाद जन्म का साल। नाम वैसा ही लें जैसा आधार पर छपा है। प्रमाणटिक यह पासवर्ड आपके लिए बना देता है।",
    pwHead=("नाम", "जन्म का साल", "पासवर्ड"), pwRows=EN["pwRows"], pwNote="खाली जगह छोड़ दी जाती है, बिंदु रखा जाता है, और छोटा नाम पूरा लिया जाता है।",
    chH="बिना सबूत के टिक नहीं",
    chP="हरा टिक तभी लगता है जब हस्ताक्षर की सच में जाँच हो चुकी हो। बदली हुई फ़ाइल पर साफ़ रिपोर्ट मिलती है, टिक नहीं।",
    checks=["हस्ताक्षर पूरी फ़ाइल पर लागू है", "हस्ताक्षर के बाद फ़ाइल बदली नहीं गई", "प्रमाणपत्र भारत सरकार के मूल प्रमाणपत्र (CCA India 2022) से जुड़ा है", "UIDAI ने हस्ताक्षर किए हैं", "प्रमाणपत्र रद्द नहीं हुए (इंटरनेट चाहिए)"],
    prH="आपकी जानकारी आपके पास",
    prP="आपका पीडीएफ, नाम, जन्म तिथि और पासवर्ड आपके कंप्यूटर पर ही रहते हैं। पासवर्ड सेव नहीं होता। ऐप सिर्फ़ रद्द प्रमाणपत्रों की सार्वजनिक सूचियाँ डाउनलोड करता है, और आप इसे बंद कर सकते हैं। कोड खुला है, इसलिए कोई भी इसे जाँच सकता है।",
    dlH="प्रमाणटिक डाउनलोड करें", dlP="मुफ़्त, बिना खाता बनाए।", dlBtn="डाउनलोड",
    dl=[("मैक", "Apple silicon या Intel वाला मैक", [("PramaanTick-macOS.dmg", ".dmg डाउनलोड करें")], "ऐप को Applications में खींचें और एक बार खोलें। फिर System Settings → Privacy & Security में Open Anyway पर क्लिक करें।"),
        ("विंडोज़", "Windows 10 या 11, 64-bit", [("PramaanTick-Windows.exe", ".exe डाउनलोड करें")], "नीली चेतावनी दिखे तो More info, फिर Run anyway पर क्लिक करें।"),
        ("लिनक्स", "Ubuntu 22.04, Debian 12 या नया, 64-bit", [("PramaanTick-Linux-amd64.deb", ".deb डाउनलोड करें"), ("PramaanTick-Linux-amd64.tar.gz", ".tar.gz डाउनलोड करें")], ".deb को सॉफ़्टवेयर ऐप से इंस्टॉल करें, या चलाएँ: sudo apt install ./PramaanTick-Linux-amd64.deb")],
    dlWhy="पहली बार चेतावनी इसलिए दिखती है क्योंकि ऐप पर पैसे वाला डेवलपर प्रमाणपत्र नहीं है। पूरा कोड और हर बिल्ड GitHub पर सबके लिए खुला है।",
    faqH="आम सवाल",
    faq=[("मेरे ई-आधार पर “Signature Not Verified” क्यों दिखता है?", "आमतौर पर फ़ाइल में कोई गड़बड़ी नहीं होती। ज़्यादातर पीडीएफ ऐप हस्ताक्षर जाँचते ही नहीं, या भारत के CCA मूल प्रमाणपत्र को नहीं पहचानते, इसलिए असली ई-आधार पर भी पीला निशान दिखता है।"),
         ("क्या हरे टिक वाली कॉपी सरकारी दस्तावेज़ है?", "यह दिखाने के लिए बनी कॉपी है, और पेज के नीचे यह लिखा होता है। टिक का मतलब है कि प्रमाणटिक ने मूल फ़ाइल जाँची है। डिजिटल हस्ताक्षर सिर्फ़ मूल फ़ाइल में रहता है, इसलिए उसे भी संभालकर रखें। कौन सी कॉपी मान्य होगी, यह हर दफ़्तर खुद तय करता है।"),
         ("क्या प्रमाणटिक मेरा आधार अपलोड करता है?", "नहीं। सब कुछ आपके कंप्यूटर पर होता है। न कोई सर्वर है, न खाता।"),
         ("क्या जानकारी के बिना किसी का आधार खुल सकता है?", "नहीं। ऐप सिर्फ़ आपके लिखे नाम और जन्म तिथि से एक बार कोशिश करता है। वह पासवर्ड का अंदाज़ा नहीं लगाता।"),
         ("“डिजिटल हस्ताक्षर नहीं है” क्यों दिखता है?", "शायद फ़ाइल प्रिंट, स्कैन या दोबारा सेव की गई है, जिससे हस्ताक्षर हट जाता है। UIDAI की वेबसाइट myaadhaar.uidai.gov.in से नई कॉपी डाउनलोड करें।"),
         ("क्या यह UIDAI का ऐप है?", "नहीं। प्रमाणटिक एक स्वतंत्र ओपन सोर्स प्रोजेक्ट है। इसका UIDAI या भारत सरकार से कोई संबंध नहीं है।")],
    foot="स्वतंत्र ओपन सोर्स ऐप। UIDAI या भारत सरकार से संबंधित नहीं।", by="बनाने वाले:", lic="MIT License", report="समस्या बताएँ", skip="सीधे सामग्री पर जाएँ",
)

ICON = {
    "ok": '<path d="M5 12.5l4.500 4.500L19 7.500"/>'.replace("500", "5"),
    "down": '<path d="M12 4v11M7.5 10.5L12 15l4.5-4.5M4 16v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2"/>',
    "code": '<path d="M8 7l-5 5 5 5M16 7l5 5-5 5"/>',
}


def svg(n):
    return f'<svg viewBox="0 0 24 24" aria-hidden="true">{ICON[n]}</svg>'


def page(t):
    e = html.escape
    url, r = SITE + t["path"], t["root"]
    ld = {"@context": "https://schema.org", "@graph": [
        {"@type": "SoftwareApplication", "name": "PramaanTick", "alternateName": "प्रमाणटिक", "description": t["desc"], "url": url, "image": SITE + "img/og.png",
         "applicationCategory": "UtilitiesApplication", "operatingSystem": "macOS, Windows, Linux", "inLanguage": ["en", "hi"], "isAccessibleForFree": True,
         "offers": {"@type": "Offer", "price": "0", "priceCurrency": "INR"}, "downloadUrl": url + "#download", "license": REPO + "/blob/main/LICENSE",
         "screenshot": SITE + "img/" + t["shot"] + ".webp", "author": {"@type": "Person", "name": "Nilesh Verma", "url": "https://nileshverma.com/"}},
        {"@type": "FAQPage", "inLanguage": t["lang"], "mainEntity": [{"@type": "Question", "name": q, "acceptedAnswer": {"@type": "Answer", "text": a}} for q, a in t["faq"]]}]}
    ldjson = json.dumps(ld, ensure_ascii=False).replace("</", "<\\/")
    lazy = 'loading="lazy"'
    img = lambda n, alt, extra: f'<img src="{r}img/{n}.webp" alt="{e(alt)}" width="1600" height="940" {extra}>'
    return f"""<!doctype html>
<html lang="{t['lang']}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{e(t['title'])}</title>
<meta name="description" content="{e(t['desc'])}">
<link rel="canonical" href="{url}">
<link rel="alternate" hreflang="en" href="{SITE}">
<link rel="alternate" hreflang="hi" href="{SITE}hi/">
<link rel="alternate" hreflang="x-default" href="{SITE}">
<meta property="og:type" content="website">
<meta property="og:site_name" content="PramaanTick">
<meta property="og:title" content="{e(t['title'])}">
<meta property="og:description" content="{e(t['desc'])}">
<meta property="og:url" content="{url}">
<meta property="og:locale" content="{t['locale']}">
<meta property="og:image" content="{SITE}img/og.png">
<meta property="og:image:width" content="1200">
<meta property="og:image:height" content="630">
<meta name="twitter:card" content="summary_large_image">
<meta name="theme-color" content="#ffffff">
<link rel="icon" href="{r}img/icon.svg" type="image/svg+xml">
<link rel="apple-touch-icon" href="{r}img/icon-180.png">
<link rel="stylesheet" href="{r}style.css">
<script type="application/ld+json">{ldjson}</script>
</head>
<body>
<a class="skip" href="#main">{e(t['skip'])}</a>
<header><div class="wrap bar">
  <a class="brand" href="./"><img src="{r}img/icon.svg" alt="" width="40" height="40">{t['app']}</a>
  <nav>{''.join(f'<a href="#{i}">{e(n)}</a>' for i, n in t['nav'])}</nav>
  <a class="lang" href="{t['other']}" hreflang="{t['otherLang']}" lang="{t['otherLang']}">{t['otherName']}</a>
</div></header>
<main id="main">
<section class="hero"><div class="wrap">
  <h1>{e(t['h1'])}</h1>
  <p class="lead">{e(t['lead'])}</p>
  <p class="cta"><a class="btn" href="#download">{svg('down')}{e(t['cta'])}</a><a class="btn alt" href="{REPO}">{svg('code')}{e(t['src'])}</a></p>
  <ul class="facts">{''.join(f'<li>{svg("ok")}{e(f)}</li>' for f in t['facts'])}</ul>
  <figure>{img(t['shot'], t['shotAlt'], 'fetchpriority="high"')}<figcaption>{e(t['caption'])}</figcaption></figure>
</div></section>
<section id="how"><div class="wrap">
  <h2>{e(t['howH'])}</h2>
  <ol class="steps">{''.join(f'<li><div><h3>{e(h)}</h3><p>{e(p)}</p></div>{img(n, a, lazy)}</li>' for h, p, n, a in t['how'])}</ol>
</div></section>
<section id="password" class="tint"><div class="wrap two">
  <div><h2>{e(t['pwH'])}</h2><p>{e(t['pwP'])}</p><p class="dim">{e(t['pwNote'])}</p></div>
  <table><thead><tr>{''.join(f'<th scope="col">{e(h)}</th>' for h in t['pwHead'])}</tr></thead><tbody>{''.join(f'<tr><td>{a}</td><td>{b}</td><td><code>{c}</code></td></tr>' for a, b, c in t['pwRows'])}</tbody></table>
</div></section>
<section id="checks"><div class="wrap two">
  <div><h2>{e(t['chH'])}</h2><p>{e(t['chP'])}</p><ul class="ticks">{''.join(f'<li>{svg("ok")}{e(c)}</li>' for c in t['checks'])}</ul></div>
  <div class="note"><h2>{e(t['prH'])}</h2><p>{e(t['prP'])}</p></div>
</div></section>
<section id="download" class="tint"><div class="wrap">
  <h2>{e(t['dlH'])}</h2><p>{e(t['dlP'])}</p>
  <div class="cards">{''.join(f'<article><h3>{e(n)}</h3><p class="dim">{e(s)}</p>' + ''.join(f'<a class="btn{" alt" if i else ""}" href="{DL}{f}">{svg("down")}{e(l)}</a>' for i, (f, l) in enumerate(fs)) + f'<p class="small">{e(h)}</p></article>' for n, s, fs, h in t['dl'])}</div>
  <p class="dim">{e(t['dlWhy'])}</p>
</div></section>
<section id="faq"><div class="wrap narrow">
  <h2>{e(t['faqH'])}</h2>
  {''.join(f'<details><summary>{e(q)}</summary><p>{e(a)}</p></details>' for q, a in t['faq'])}
</div></section>
</main>
<footer><div class="wrap">
  <p>{e(t['foot'])}</p>
  <p>{e(t['by'])} <a href="https://nileshverma.com/">Nilesh Verma</a> · <a href="{REPO}">GitHub</a> · <a href="{REPO}/blob/main/LICENSE">{t['lic']}</a> · <a href="{REPO}/issues">{e(t['report'])}</a></p>
</div></footer>
</body>
</html>
"""


for t in (EN, HI):
    f = OUT / t["path"] / "index.html"
    f.parent.mkdir(parents=True, exist_ok=True)
    f.write_text(page(t), encoding="utf-8")
alt = f'<xhtml:link rel="alternate" hreflang="en" href="{SITE}"/><xhtml:link rel="alternate" hreflang="hi" href="{SITE}hi/"/>'
(OUT / "sitemap.xml").write_text('<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">'
                                 + "".join(f"\n<url><loc>{SITE}{p}</loc>{alt}</url>" for p in ("", "hi/")) + "\n</urlset>\n", encoding="utf-8")
(OUT / ".nojekyll").touch()
