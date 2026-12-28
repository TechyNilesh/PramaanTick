// Text of the app in English and Hindi. MSG translates what the Go code says.
const TEXT = {
  en: {
    app: "PramaanTick", tagline: "Unlock & verify e-Aadhaar PDFs", step1: "Add PDF", step2: "Verify", step3: "Save",
    drop: "Drop your e-Aadhaar PDF here", dropSub: "or click to choose the file", other: "Click to choose another file",
    name: "Name, exactly as printed on the Aadhaar", dob: "Date of birth", dobPh: "DD/MM/YYYY or just the year",
    pw: "PDF password", usePw: "I know the password", useName: "Make it from my name and date of birth", showPw: "Show password",
    online: "Also check online that the certificates are not revoked", onlineSub: "Downloads public lists only. Your file never leaves this computer.",
    go: "Unlock and verify", goOpen: "Verify", busy: "Checking…",
    valid: "Signature valid", invalid: "Not verified", who: (s, d) => `Signed by ${s} on ${d} IST`, noCopy: "A verified copy cannot be made for this file.",
    saveDisplay: "Save verified display copy", saveUnlocked: "Save unlocked copy", saved: "Saved: ",
    hint: "Keep the original file. Only the original carries the digital signature. Saved copies open without a password, so share them with care.",
    footer: "Independent app. Not affiliated with UIDAI.",
    empty: "Your Aadhaar will appear here", emptySub: "Add the PDF to begin", locked: "This PDF is locked", lockedSub: "Fill in the details to open and see it",
    loading: "Preparing the preview…", ready: "Ready to verify", readySub: "Click Verify to check and see it", pvValid: "Preview of the verified display copy", pvPlain: "Preview (not verified)", pv: "Document preview",
    zoomIn: "Zoom in", zoomOut: "Zoom out", choose: "Choose your e-Aadhaar PDF",
    pass: "Passed", fail: "Failed", note: "Note", skip: "Not reached",
    wrongName: "That did not open the file. Enter the name exactly as printed on the Aadhaar, or use “I know the password”.",
    typePw: "Type the password.", noPreview: "The preview could not be shown, but you can still save the copies.",
  },
  hi: {
    app: "प्रमाणटिक", tagline: "ई-आधार पीडीएफ खोलें और जाँचें", step1: "पीडीएफ जोड़ें", step2: "जाँचें", step3: "सेव करें",
    drop: "अपना ई-आधार पीडीएफ यहाँ छोड़ें", dropSub: "या फ़ाइल चुनने के लिए क्लिक करें", other: "दूसरी फ़ाइल चुनने के लिए क्लिक करें",
    name: "नाम, अंग्रेज़ी में, जैसा आधार पर छपा है", dob: "जन्म तिथि", dobPh: "DD/MM/YYYY या सिर्फ़ साल",
    pw: "पीडीएफ का पासवर्ड", usePw: "मुझे पासवर्ड पता है", useName: "मेरे नाम और जन्म तिथि से पासवर्ड बनाएँ", showPw: "पासवर्ड दिखाएँ",
    online: "ऑनलाइन यह भी जाँचें कि प्रमाणपत्र रद्द तो नहीं हुए", onlineSub: "सिर्फ़ सार्वजनिक सूचियाँ डाउनलोड होती हैं। आपकी फ़ाइल इस कंप्यूटर से बाहर नहीं जाती।",
    go: "खोलें और जाँचें", goOpen: "जाँचें", busy: "जाँच हो रही है…",
    valid: "हस्ताक्षर सही है", invalid: "सत्यापित नहीं हुआ", who: (s, d) => `${s} ने ${d} IST पर हस्ताक्षर किए`, noCopy: "इस फ़ाइल की सत्यापित कॉपी नहीं बन सकती।",
    saveDisplay: "हरे टिक वाली सत्यापित कॉपी सेव करें", saveUnlocked: "बिना पासवर्ड की कॉपी सेव करें", saved: "सेव हो गई: ",
    hint: "मूल फ़ाइल संभालकर रखें। डिजिटल हस्ताक्षर सिर्फ़ उसी में होता है। सेव की गई कॉपी बिना पासवर्ड के खुलती है, इसलिए सोच-समझकर साझा करें।",
    footer: "स्वतंत्र ऐप। UIDAI से संबंधित नहीं।",
    empty: "आपका आधार यहाँ दिखेगा", emptySub: "शुरू करने के लिए पीडीएफ जोड़ें", locked: "यह पीडीएफ लॉक है", lockedSub: "खोलने और देखने के लिए जानकारी भरें",
    loading: "प्रीव्यू तैयार हो रहा है…", ready: "जाँच के लिए तैयार", readySub: "देखने के लिए “जाँचें” पर क्लिक करें", pvValid: "सत्यापित कॉपी का प्रीव्यू", pvPlain: "प्रीव्यू (सत्यापित नहीं)", pv: "दस्तावेज़ का प्रीव्यू",
    zoomIn: "बड़ा करें", zoomOut: "छोटा करें", choose: "अपना ई-आधार पीडीएफ चुनें",
    pass: "सफल", fail: "असफल", note: "ध्यान दें", skip: "जाँच नहीं हुई",
    wrongName: "इससे फ़ाइल नहीं खुली। नाम ठीक वैसा ही लिखें जैसा आधार पर छपा है, या “मुझे पासवर्ड पता है” चुनें।",
    typePw: "पासवर्ड लिखें।", noPreview: "प्रीव्यू नहीं दिख सका, पर आप कॉपी सेव कर सकते हैं।",
  },
};

const MSG = {
  "Signature covers the whole file": "हस्ताक्षर पूरी फ़ाइल पर लागू है",
  "File unchanged since it was signed": "हस्ताक्षर के बाद फ़ाइल बदली नहीं गई",
  "Certificate traces back to the Government of India root": "प्रमाणपत्र भारत सरकार के मूल प्रमाणपत्र से जुड़ा है",
  "Signed by UIDAI": "UIDAI ने हस्ताक्षर किए हैं",
  "Certificates not revoked": "प्रमाणपत्र रद्द नहीं हुए",
  "enter the name in English letters, exactly as printed on the Aadhaar": "नाम अंग्रेज़ी अक्षरों में लिखें, जैसा आधार पर छपा है।",
  "enter the date of birth as DD/MM/YYYY, or just the year": "जन्म तिथि DD/MM/YYYY में लिखें, या सिर्फ़ साल।",
  "that password does not open this file": "इस पासवर्ड से यह फ़ाइल नहीं खुलती।",
  "this file is not a PDF that can be read": "यह पीडीएफ पढ़ी नहीं जा सकी।",
  "a display copy is only made when every check passes": "सत्यापित कॉपी तभी बनती है जब सभी जाँच सफल हों।",
  "the signature mark was not found on the page": "पेज पर हस्ताक्षर का निशान नहीं मिला।",
  "the signature mark has no size": "पेज पर हस्ताक्षर का निशान नहीं मिला।",
  "This file could not be opened.": "यह फ़ाइल नहीं खुल सकी।",
  "This file is too big to be an e-Aadhaar.": "यह फ़ाइल ई-आधार के हिसाब से बहुत बड़ी है।",
  "This is not a PDF file.": "यह पीडीएफ फ़ाइल नहीं है।",
  "Choose a file first.": "पहले फ़ाइल चुनें।",
  "Unlock the file first.": "पहले फ़ाइल खोलें।",
  "Choose another name. The original signed file must not be replaced.": "दूसरा नाम चुनें। मूल हस्ताक्षरित फ़ाइल को बदला नहीं जा सकता।",
  "This PDF has no digital signature. Use the file exactly as downloaded from UIDAI, not a printed or re-saved copy.": "इस पीडीएफ में डिजिटल हस्ताक्षर नहीं है। UIDAI से डाउनलोड की गई मूल फ़ाइल ही इस्तेमाल करें, प्रिंट की हुई या दोबारा सेव की हुई नहीं।",
  "This PDF has more than one signature, which an e-Aadhaar should not have.": "इस पीडीएफ में एक से ज़्यादा हस्ताक्षर हैं, जो ई-आधार में नहीं होने चाहिए।",
  "Something was added to this file after it was signed, or part of it is missing.": "हस्ताक्षर के बाद फ़ाइल में कुछ जोड़ा गया है, या उसका कोई हिस्सा गायब है।",
  "The signature area of this file is damaged.": "फ़ाइल में हस्ताक्षर वाला हिस्सा ख़राब है।",
  "The file was changed after it was signed.": "हस्ताक्षर के बाद फ़ाइल बदली गई है।",
  "The signature does not match its certificate.": "हस्ताक्षर अपने प्रमाणपत्र से मेल नहीं खाता।",
  "The certificate is not meant for signing documents.": "यह प्रमाणपत्र दस्तावेज़ पर हस्ताक्षर के लिए नहीं है।",
  "The signing time is missing or in the future, so the certificate dates cannot be checked. Check this computer's clock.": "हस्ताक्षर का समय नहीं मिला या भविष्य का है। इस कंप्यूटर की घड़ी जाँचें।",
  "Not checked, because the online check is off.": "जाँच नहीं हुई, क्योंकि ऑनलाइन जाँच बंद है।",
};

// Messages with a changing part.
const MSG_RE = [
  [/^The signature could not be read/, () => "हस्ताक्षर पढ़ा नहीं जा सका।"],
  [/^The signer could not be traced to the CCA India 2022 root/, () => "हस्ताक्षर करने वाला CCA India 2022 से नहीं जुड़ा मिला। अगर यह पुराना ई-आधार है, तो UIDAI से नया डाउनलोड करके फिर कोशिश करें।"],
  [/^The signature is real, but it belongs to (.*), not UIDAI\.$/, m => `हस्ताक्षर असली है, पर UIDAI का नहीं, ${m[1]} का है।`],
  [/^(.*) has been revoked\.$/, m => `${m[1]} रद्द हो चुका है।`],
  [/^Could not be confirmed: /, () => "पुष्टि नहीं हो सकी। इंटरनेट जाँचकर फिर कोशिश करें।"],
  [/^this file is not a PDF that can be read/, () => "यह पीडीएफ पढ़ी नहीं जा सकी।"],
];

function translate(msg, lang) {
  if (lang !== "hi" || !msg) return msg;
  if (MSG[msg]) return MSG[msg];
  for (const [re, f] of MSG_RE) { const m = re.exec(msg); if (m) return f(m); }
  return msg;
}
if (typeof module !== "undefined") module.exports = { TEXT, translate };
