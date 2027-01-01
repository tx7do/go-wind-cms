// DO NOT EDIT. This is code generated via package:intl/generate_localized.dart
// This is a library that provides messages for a id_ID locale. All the
// messages from the main program should be duplicated here with the same
// function name.

// Ignore issues from commonly used lints in this file.
// ignore_for_file:unnecessary_brace_in_string_interps, unnecessary_new
// ignore_for_file:prefer_single_quotes,comment_references, directives_ordering
// ignore_for_file:annotate_overrides,prefer_generic_function_type_aliases
// ignore_for_file:unused_import, file_names, avoid_escaping_inner_quotes
// ignore_for_file:unnecessary_string_interpolations, unnecessary_string_escapes

import 'package:intl/intl.dart';
import 'package:intl/message_lookup_by_library.dart';

final messages = new MessageLookup();

typedef String MessageIfAbsent(String messageStr, List<dynamic> args);

class MessageLookup extends MessageLookupByLibrary {
  String get localeName => 'id_ID';

  static String m0(count) => "${count} postingan";

  static String m1(count) => "${count} artikel";

  static String m2(count) => "Menyimpan ${count} artikel ke bookmark";

  static String m3(query) => "Tidak ditemukan hasil untuk \"${query}\"";

  static String m4(count) => "Artikel Terkait (${count})";

  static String m5(count) => "Komentar (${count})";

  static String m6(days) => "${days} hari yang lalu";

  static String m7(weeks) => "${weeks} minggu yang lalu";

  static String m8(month, day) => "${day}/${month}";

  static String m9(year, month, day) => "${day}/${month}/${year}";

  static String m10(count) => "${count} artikel terkait";

  final messages = _notInlinedMessages(_notInlinedMessages);
  static Map<String, Function> _notInlinedMessages(_) => <String, Function>{
    "about": MessageLookupByLibrary.simpleMessage("Tentang"),
    "aboutFeature1Desc": MessageLookupByLibrary.simpleMessage("Buat, edit, dan publikasikan konten dengan editor yang intuitif dan bertenaga"),
    "aboutFeature1Title": MessageLookupByLibrary.simpleMessage("Manajemen Konten"),
    "aboutFeature2Desc": MessageLookupByLibrary.simpleMessage("Internasionalisasi bawaan untuk melayani audiens global dengan mudah"),
    "aboutFeature2Title": MessageLookupByLibrary.simpleMessage("Dukungan Multibahasa"),
    "aboutFeature3Desc": MessageLookupByLibrary.simpleMessage("Pengalaman mulus di seluruh platform Web, iOS, Android, dan desktop"),
    "aboutFeature3Title": MessageLookupByLibrary.simpleMessage("Lintas Platform"),
    "aboutSubtitle": MessageLookupByLibrary.simpleMessage("Sistem manajemen konten modern yang didukung oleh Go dan Flutter"),
    "aboutTechStack": MessageLookupByLibrary.simpleMessage("Dibangun dengan"),
    "allLoaded": MessageLookupByLibrary.simpleMessage("— Semua Dimuat —"),
    "allPosts": MessageLookupByLibrary.simpleMessage("Semua Postingan"),
    "appName": MessageLookupByLibrary.simpleMessage("GoWind CMS"),
    "appearance": MessageLookupByLibrary.simpleMessage("Tampilan"),
    "backToHome": MessageLookupByLibrary.simpleMessage("Kembali ke Beranda"),
    "bookmarkHint": MessageLookupByLibrary.simpleMessage("Ketuk tombol bookmark saat membaca untuk menyimpan"),
    "bookmarkedCount": m2,
    "bookmarkedPostsLabel": MessageLookupByLibrary.simpleMessage("Tersimpan di Bookmark"),
    "bookmarks": MessageLookupByLibrary.simpleMessage("Bookmark"),
    "browseCategories": MessageLookupByLibrary.simpleMessage("Jelajahi Kategori"),
    "browseHistory": MessageLookupByLibrary.simpleMessage("Riwayat Penjelajahan"),
    "cancel": MessageLookupByLibrary.simpleMessage("Batal"),
    "comments": MessageLookupByLibrary.simpleMessage("Komentar"),
    "commentsCount": m5,
    "confirm": MessageLookupByLibrary.simpleMessage("Konfirmasi"),
    "contactCommunity": MessageLookupByLibrary.simpleMessage("Komunitas"),
    "contactCommunityDesc": MessageLookupByLibrary.simpleMessage("Bergabunglah dengan komunitas pengembang kami di GitHub untuk melaporkan masalah, berbagi ide, dan berkontribusi pada proyek."),
    "contactEmail": MessageLookupByLibrary.simpleMessage("Email / Nomor HP"),
    "contactEmailDesc": MessageLookupByLibrary.simpleMessage("Anda dapat menghubungi kami melalui email di support@gowind.dev untuk pertanyaan, saran, atau masukan. Kami biasanya merespons dalam 1-2 hari kerja."),
    "contactUs": MessageLookupByLibrary.simpleMessage("Hubungi Kami"),
    "contactWebsite": MessageLookupByLibrary.simpleMessage("Situs Web"),
    "contactWebsiteDesc": MessageLookupByLibrary.simpleMessage("Kunjungi situs web resmi kami gowind.dev untuk pembaruan terbaru, dokumentasi, dan sumber daya komunitas."),
    "dark": MessageLookupByLibrary.simpleMessage("Gelap"),
    "darkMode": MessageLookupByLibrary.simpleMessage("Mode Gelap"),
    "daysAgo": m6,
    "disclaimer": MessageLookupByLibrary.simpleMessage("Penafian"),
    "disclaimerContent1Desc": MessageLookupByLibrary.simpleMessage("Informasi yang disediakan di platform ini hanya untuk tujuan informasi umum. Kami tidak memberikan jaminan atas kelengkapan, keakuratan, atau keandalan konten. Segala tindakan yang Anda ambil berdasarkan informasi tersebut sepenuhnya menjadi risiko Anda sendiri."),
    "disclaimerContent1Title": MessageLookupByLibrary.simpleMessage("Akurasi Konten"),
    "disclaimerContent2Desc": MessageLookupByLibrary.simpleMessage("Platform ini mungkin berisi tautan ke situs web eksternal. Kami tidak memiliki kendali atas konten dan sifat situs-situs tersebut serta tidak bertanggung jawab atas kerugian akibat menelusuri atau menggunakannya."),
    "disclaimerContent2Title": MessageLookupByLibrary.simpleMessage("Tautan Eksternal"),
    "disclaimerContent3Desc": MessageLookupByLibrary.simpleMessage("Dalam keadaan apa pun kami tidak bertanggung jawab atas kerugian langsung, tidak langsung, insidental, konsekuensial, atau khusus yang timbul dari atau sehubungan dengan penggunaan platform ini."),
    "disclaimerContent3Title": MessageLookupByLibrary.simpleMessage("Batasan Tanggung Jawab"),
    "discover": MessageLookupByLibrary.simpleMessage("Jelajahi"),
    "errorAccessTokenNotFound": MessageLookupByLibrary.simpleMessage("Token akses tidak ditemukan"),
    "errorBadGateway": MessageLookupByLibrary.simpleMessage("Kesalahan gateway"),
    "errorBadRequest": MessageLookupByLibrary.simpleMessage("Permintaan tidak valid"),
    "errorConflict": MessageLookupByLibrary.simpleMessage("Konflik data. Silakan segarkan dan coba lagi"),
    "errorDefault": MessageLookupByLibrary.simpleMessage("Operasi gagal. Silakan coba lagi nanti."),
    "errorDeleteFailed": MessageLookupByLibrary.simpleMessage("Gagal menghapus"),
    "errorDepartmentNotFound": MessageLookupByLibrary.simpleMessage("Departemen tidak ditemukan"),
    "errorDownloadFailed": MessageLookupByLibrary.simpleMessage("Gagal mengunduh"),
    "errorExpectationFailed": MessageLookupByLibrary.simpleMessage("Ekspektasi gagal"),
    "errorFailedDependency": MessageLookupByLibrary.simpleMessage("Operasi dependen gagal"),
    "errorFileNotFound": MessageLookupByLibrary.simpleMessage("File tidak ditemukan"),
    "errorFileTooLarge": MessageLookupByLibrary.simpleMessage("File terlalu besar"),
    "errorForbidden": MessageLookupByLibrary.simpleMessage("Anda tidak memiliki izin untuk melakukan tindakan ini"),
    "errorGatewayTimeout": MessageLookupByLibrary.simpleMessage("Gateway kehabisan waktu"),
    "errorGone": MessageLookupByLibrary.simpleMessage("Sumber daya tidak lagi tersedia"),
    "errorHttpVersionNotSupported": MessageLookupByLibrary.simpleMessage("Versi HTTP tidak didukung"),
    "errorImATeapot": MessageLookupByLibrary.simpleMessage("Server menolak memproses permintaan"),
    "errorIncorrectAccessToken": MessageLookupByLibrary.simpleMessage("Token akses salah"),
    "errorIncorrectAppSecret": MessageLookupByLibrary.simpleMessage("Kunci rahasia aplikasi salah"),
    "errorIncorrectRefreshToken": MessageLookupByLibrary.simpleMessage("Token refresh salah"),
    "errorInsufficientStorage": MessageLookupByLibrary.simpleMessage("Ruang penyimpanan tidak cukup"),
    "errorInternalServerError": MessageLookupByLibrary.simpleMessage("Kesalahan internal server"),
    "errorInvalidGrantType": MessageLookupByLibrary.simpleMessage("Jenis otorisasi tidak didukung"),
    "errorInvalidPassword": MessageLookupByLibrary.simpleMessage("Nama pengguna atau kata sandi salah"),
    "errorInvalidToken": MessageLookupByLibrary.simpleMessage("Token tidak valid"),
    "errorInvalidUserid": MessageLookupByLibrary.simpleMessage("ID pengguna tidak valid"),
    "errorLengthRequired": MessageLookupByLibrary.simpleMessage("Header Content-Length diperlukan"),
    "errorLocked": MessageLookupByLibrary.simpleMessage("Sumber daya terkunci"),
    "errorLoopDetected": MessageLookupByLibrary.simpleMessage("Loop permintaan terdeteksi"),
    "errorMethodNotAllowed": MessageLookupByLibrary.simpleMessage("Metode HTTP tidak diizinkan"),
    "errorMisdirectedRequest": MessageLookupByLibrary.simpleMessage("Permintaan salah arah"),
    "errorNetworkAuthenticationRequired": MessageLookupByLibrary.simpleMessage("Autentikasi jaringan diperlukan"),
    "errorNetworkConnectTimeoutError": MessageLookupByLibrary.simpleMessage("Koneksi jaringan kehabisan waktu"),
    "errorNetworkError": MessageLookupByLibrary.simpleMessage("Kesalahan jaringan. Periksa koneksi Anda."),
    "errorNetworkReadTimeoutError": MessageLookupByLibrary.simpleMessage("Pembacaan jaringan kehabisan waktu"),
    "errorNotAcceptable": MessageLookupByLibrary.simpleMessage("Permintaan tidak dapat diterima"),
    "errorNotExtended": MessageLookupByLibrary.simpleMessage("Ekstensi lanjutan diperlukan"),
    "errorNotFound": MessageLookupByLibrary.simpleMessage("Sumber daya yang diminta tidak ditemukan"),
    "errorNotImplemented": MessageLookupByLibrary.simpleMessage("Belum diimplementasikan"),
    "errorOccurred": MessageLookupByLibrary.simpleMessage("Terjadi Kesalahan!"),
    "errorOrganizationNotFound": MessageLookupByLibrary.simpleMessage("Organisasi tidak ditemukan"),
    "errorPayloadTooLarge": MessageLookupByLibrary.simpleMessage("Payload permintaan terlalu besar"),
    "errorPaymentRequired": MessageLookupByLibrary.simpleMessage("Pembayaran diperlukan"),
    "errorPositionNotFound": MessageLookupByLibrary.simpleMessage("Jabatan tidak ditemukan"),
    "errorPreconditionFailed": MessageLookupByLibrary.simpleMessage("Prasyarat gagal"),
    "errorPreconditionRequired": MessageLookupByLibrary.simpleMessage("Prasyarat diperlukan"),
    "errorProxyAuthenticationRequired": MessageLookupByLibrary.simpleMessage("Autentikasi proxy diperlukan"),
    "errorRangeNotSatisfiable": MessageLookupByLibrary.simpleMessage("Rentang yang diminta tidak dapat dipenuhi"),
    "errorRefreshTokenNotFound": MessageLookupByLibrary.simpleMessage("Token refresh tidak ditemukan"),
    "errorRequestHeaderFieldsTooLarge": MessageLookupByLibrary.simpleMessage("Header permintaan terlalu besar"),
    "errorRequestTimeout": MessageLookupByLibrary.simpleMessage("Permintaan kehabisan waktu"),
    "errorRoleNotFound": MessageLookupByLibrary.simpleMessage("Peran tidak ditemukan"),
    "errorServiceUnavailable": MessageLookupByLibrary.simpleMessage("Layanan sementara tidak tersedia"),
    "errorTenantNotFound": MessageLookupByLibrary.simpleMessage("Tenant tidak ditemukan"),
    "errorTimeout": MessageLookupByLibrary.simpleMessage("Permintaan habis waktu. Silakan coba lagi nanti."),
    "errorTokenExpired": MessageLookupByLibrary.simpleMessage("Sesi kedaluwarsa. Silakan masuk lagi"),
    "errorTokenNotExist": MessageLookupByLibrary.simpleMessage("Token tidak ditemukan"),
    "errorTooEarly": MessageLookupByLibrary.simpleMessage("Permintaan dikirim terlalu awal"),
    "errorTooManyRequests": MessageLookupByLibrary.simpleMessage("Terlalu banyak permintaan. Harap perlambat"),
    "errorUnauthorized": MessageLookupByLibrary.simpleMessage("Belum masuk atau sesi kedaluwarsa"),
    "errorUnavailableForLegalReasons": MessageLookupByLibrary.simpleMessage("Tidak tersedia karena alasan hukum"),
    "errorUnprocessableEntity": MessageLookupByLibrary.simpleMessage("Tidak dapat memproses data permintaan"),
    "errorUnsupportedMediaType": MessageLookupByLibrary.simpleMessage("Tipe media tidak didukung"),
    "errorUpgradeRequired": MessageLookupByLibrary.simpleMessage("Peningkatan diperlukan"),
    "errorUploadFailed": MessageLookupByLibrary.simpleMessage("Gagal mengunggah"),
    "errorUriTooLong": MessageLookupByLibrary.simpleMessage("URI permintaan terlalu panjang"),
    "errorUserFreeze": MessageLookupByLibrary.simpleMessage("Akun ini telah ditangguhkan"),
    "errorUserNotFound": MessageLookupByLibrary.simpleMessage("Pengguna tidak ditemukan"),
    "errorVariantAlsoNegotiates": MessageLookupByLibrary.simpleMessage("Kesalahan negosiasi varian"),
    "featureNotAvailable": MessageLookupByLibrary.simpleMessage("Fitur ini akan segera hadir"),
    "followSystem": MessageLookupByLibrary.simpleMessage("Manajemen Sistem"),
    "footerText": MessageLookupByLibrary.simpleMessage("© 2026 GoWind CMS  ·  Didukung oleh Flutter"),
    "guestUser": MessageLookupByLibrary.simpleMessage("Tamu"),
    "home": MessageLookupByLibrary.simpleMessage("Beranda"),
    "hotSearch": MessageLookupByLibrary.simpleMessage("Pencarian Populer"),
    "hotTags": MessageLookupByLibrary.simpleMessage("Tag Populer"),
    "language": MessageLookupByLibrary.simpleMessage("Bahasa Skrip"),
    "latestPosts": MessageLookupByLibrary.simpleMessage("Postingan Terbaru"),
    "light": MessageLookupByLibrary.simpleMessage("Terang"),
    "likes": MessageLookupByLibrary.simpleMessage("Suka"),
    "login": MessageLookupByLibrary.simpleMessage("Masuk"),
    "loginButton": MessageLookupByLibrary.simpleMessage("Masuk"),
    "loginFailed": MessageLookupByLibrary.simpleMessage("Gagal masuk, periksa nama pengguna dan kata sandi"),
    "loginForMore": MessageLookupByLibrary.simpleMessage("Masuk untuk fitur selengkapnya"),
    "loginSuccess": MessageLookupByLibrary.simpleMessage("Berhasil masuk"),
    "logout": MessageLookupByLibrary.simpleMessage("Keluar"),
    "logoutConfirm": MessageLookupByLibrary.simpleMessage("Apakah Anda yakin ingin keluar?"),
    "manageComments": MessageLookupByLibrary.simpleMessage("Kelola komentar Anda"),
    "me": MessageLookupByLibrary.simpleMessage("Saya"),
    "monthDay": m8,
    "myBookmarks": MessageLookupByLibrary.simpleMessage("Bookmark Saya"),
    "myComments": MessageLookupByLibrary.simpleMessage("Komentar Saya"),
    "noBookmarks": MessageLookupByLibrary.simpleMessage("Belum ada artikel yang disimpan ke bookmark"),
    "noCommentsYet": MessageLookupByLibrary.simpleMessage("Belum ada komentar"),
    "noNewMessages": MessageLookupByLibrary.simpleMessage("Tidak ada pesan baru"),
    "noRelatedPosts": MessageLookupByLibrary.simpleMessage("Belum ada artikel terkait"),
    "noSearchResults": m3,
    "notifications": MessageLookupByLibrary.simpleMessage("Manajemen Notifikasi"),
    "pageNotFound": MessageLookupByLibrary.simpleMessage("Halaman Tidak Ditemukan"),
    "pageNotFoundDesc": MessageLookupByLibrary.simpleMessage("Maaf, halaman yang Anda cari tidak ada atau telah dipindahkan."),
    "password": MessageLookupByLibrary.simpleMessage("Kata Sandi"),
    "passwordHint": MessageLookupByLibrary.simpleMessage("Masukkan kata sandi"),
    "postsCount": m0,
    "postsCountFull": m1,
    "privacyContent1Desc": MessageLookupByLibrary.simpleMessage("Kami hanya mengumpulkan informasi pribadi minimal yang diperlukan untuk menyediakan layanan. Ini dapat mencakup alamat email, nama pengguna, dan preferensi penggunaan Anda. Kami tidak menjual atau membagikan data pribadi Anda kepada pihak ketiga."),
    "privacyContent1Title": MessageLookupByLibrary.simpleMessage("Pengumpulan Informasi"),
    "privacyContent2Desc": MessageLookupByLibrary.simpleMessage("Data Anda disimpan dengan aman di server kami menggunakan enkripsi standar industri. Kami hanya menyimpan data Anda selama diperlukan untuk menyediakan layanan atau sebagaimana diwajibkan oleh hukum."),
    "privacyContent2Title": MessageLookupByLibrary.simpleMessage("Penyimpanan Data"),
    "privacyContent3Desc": MessageLookupByLibrary.simpleMessage("Kami menggunakan cookie esensial untuk memastikan platform berfungsi dengan baik. Cookie analitik dapat digunakan untuk meningkatkan pengalaman pengguna, yang dapat dinonaktifkan di pengaturan browser Anda."),
    "privacyContent3Title": MessageLookupByLibrary.simpleMessage("Cookie & Pelacakan"),
    "privacyContent4Desc": MessageLookupByLibrary.simpleMessage("Anda berhak mengakses, memperbaiki, atau menghapus data pribadi Anda kapan saja. Hubungi tim dukungan kami untuk permintaan terkait privasi."),
    "privacyContent4Title": MessageLookupByLibrary.simpleMessage("Hak Anda"),
    "privacyPolicy": MessageLookupByLibrary.simpleMessage("Kebijakan Privasi"),
    "readPosts": MessageLookupByLibrary.simpleMessage("Artikel Dibaca"),
    "readingStats": MessageLookupByLibrary.simpleMessage("Statistik Membaca"),
    "readingTime": MessageLookupByLibrary.simpleMessage("Waktu Baca"),
    "recommend": MessageLookupByLibrary.simpleMessage("Rekomendasikan"),
    "recommendedReading": MessageLookupByLibrary.simpleMessage("Bacaan Rekomendasi"),
    "relatedArticles": MessageLookupByLibrary.simpleMessage("Artikel Terkait"),
    "relatedPostsCount": m4,
    "relatedPostsCountFull": m10,
    "relatedTags": MessageLookupByLibrary.simpleMessage("Tag Terkait"),
    "reply": MessageLookupByLibrary.simpleMessage("Balas"),
    "search": MessageLookupByLibrary.simpleMessage("Cari"),
    "searchHint": MessageLookupByLibrary.simpleMessage("Cari artikel, tag..."),
    "settings": MessageLookupByLibrary.simpleMessage("Pengaturan"),
    "share": MessageLookupByLibrary.simpleMessage("Bagikan"),
    "termsContent1Desc": MessageLookupByLibrary.simpleMessage("Dengan mengakses dan menggunakan platform ini, Anda setuju untuk terikat oleh Ketentuan Layanan ini. Jika Anda tidak menyetujui bagian mana pun dari ketentuan ini, Anda tidak boleh menggunakan platform ini."),
    "termsContent1Title": MessageLookupByLibrary.simpleMessage("Penerimaan Ketentuan"),
    "termsContent2Desc": MessageLookupByLibrary.simpleMessage("Anda bertanggung jawab menjaga kerahasiaan akun Anda. Anda setuju untuk tidak memposting konten yang melanggar hukum, berbahaya, mengancam, kasar, atau tidak pantas."),
    "termsContent2Title": MessageLookupByLibrary.simpleMessage("Tanggung Jawab Pengguna"),
    "termsContent3Desc": MessageLookupByLibrary.simpleMessage("Pengguna dilarang mencoba memperoleh akses tidak sah ke sistem kami, mengganggu operasi platform, atau menggunakan alat otomatis untuk mengambil atau mengumpulkan data tanpa izin."),
    "termsContent3Title": MessageLookupByLibrary.simpleMessage("Aktivitas Terlarang"),
    "termsContent4Desc": MessageLookupByLibrary.simpleMessage("Kami berhak mengubah ketentuan ini kapan saja. Penggunaan platform secara berkelanjutan setelah perubahan dianggap sebagai penerimaan terhadap ketentuan yang diperbarui."),
    "termsContent4Title": MessageLookupByLibrary.simpleMessage("Perubahan"),
    "termsOfService": MessageLookupByLibrary.simpleMessage("Ketentuan Layanan"),
    "themeColor": MessageLookupByLibrary.simpleMessage("Warna Tema"),
    "themeLanguagePrefs": MessageLookupByLibrary.simpleMessage("Tema, bahasa & preferensi"),
    "today": MessageLookupByLibrary.simpleMessage("Hari Ini"),
    "username": MessageLookupByLibrary.simpleMessage("Nama Pengguna"),
    "usernameHint": MessageLookupByLibrary.simpleMessage("Masukkan nama pengguna"),
    "versionInfo": MessageLookupByLibrary.simpleMessage("Info versi & bantuan"),
    "viewReadingHistory": MessageLookupByLibrary.simpleMessage("Lihat riwayat baca"),
    "views": MessageLookupByLibrary.simpleMessage("Tayangan"),
    "weeksAgo": m7,
    "welcomeBack": MessageLookupByLibrary.simpleMessage("Selamat datang kembali"),
    "writeComment": MessageLookupByLibrary.simpleMessage("Tulis komentar Anda..."),
    "yearMonthDay": m9,
    "yesterday": MessageLookupByLibrary.simpleMessage("Kemarin"),
  };
}
