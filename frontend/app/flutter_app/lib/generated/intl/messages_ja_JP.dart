// DO NOT EDIT. This is code generated via package:intl/generate_localized.dart
// This is a library that provides messages for a ja_JP locale. All the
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
  String get localeName => 'ja_JP';

  static String m0(count) => "${count} 記事をブックマーク済み";

  static String m1(count) => "コメント (${count})";

  static String m2(days) => "${days} 日前";

  static String m3(month, day) => "${month}月${day}日";

  static String m4(query) => "「${query}」に関する結果が見つかりませんでした";

  static String m5(count) => "${count} 件";

  static String m6(count) => "${count} 記事";

  static String m7(count) => "関連記事 (${count})";

  static String m8(count) => "関連記事 ${count} 件";

  static String m9(weeks) => "${weeks} 週間前";

  static String m10(year, month, day) => "${year}年${month}月${day}日";

  final messages = _notInlinedMessages(_notInlinedMessages);
  static Map<String, Function> _notInlinedMessages(_) => <String, Function>{
    "about": MessageLookupByLibrary.simpleMessage("このアプリについて"),
    "aboutFeature1Desc": MessageLookupByLibrary.simpleMessage(
      "直感的で強力なエディタでコンテンツの作成、編集、公開ができます",
    ),
    "aboutFeature1Title": MessageLookupByLibrary.simpleMessage("コンテンツ管理"),
    "aboutFeature2Desc": MessageLookupByLibrary.simpleMessage(
      "国際化機能を内蔵し、世界中のユーザーに簡単に届けられます",
    ),
    "aboutFeature2Title": MessageLookupByLibrary.simpleMessage("多言語対応"),
    "aboutFeature3Desc": MessageLookupByLibrary.simpleMessage(
      "Web、iOS、Android、デスクトップでシームレスな体験を提供します",
    ),
    "aboutFeature3Title": MessageLookupByLibrary.simpleMessage("クロスプラットフォーム"),
    "aboutSubtitle": MessageLookupByLibrary.simpleMessage(
      "Go と Flutter で構築されたモダンなコンテンツ管理システム",
    ),
    "aboutTechStack": MessageLookupByLibrary.simpleMessage("使用技術"),
    "allLoaded": MessageLookupByLibrary.simpleMessage("— すべて読み込み済み —"),
    "allPosts": MessageLookupByLibrary.simpleMessage("すべての記事"),
    "appName": MessageLookupByLibrary.simpleMessage("GoWind CMS"),
    "appearance": MessageLookupByLibrary.simpleMessage("外観"),
    "backToHome": MessageLookupByLibrary.simpleMessage("ホームに戻る"),
    "bookmarkHint": MessageLookupByLibrary.simpleMessage(
      "記事を読みながらブックマークボタンをタップして保存できます",
    ),
    "bookmarkedCount": m0,
    "bookmarkedPostsLabel": MessageLookupByLibrary.simpleMessage("ブックマーク済み"),
    "bookmarks": MessageLookupByLibrary.simpleMessage("ブックマーク"),
    "browseCategories": MessageLookupByLibrary.simpleMessage("カテゴリを見る"),
    "browseHistory": MessageLookupByLibrary.simpleMessage("閲覧履歴"),
    "cancel": MessageLookupByLibrary.simpleMessage("キャンセル"),
    "comments": MessageLookupByLibrary.simpleMessage("コメント"),
    "commentsCount": m1,
    "confirm": MessageLookupByLibrary.simpleMessage("確認"),
    "contactCommunity": MessageLookupByLibrary.simpleMessage("コミュニティ"),
    "contactCommunityDesc": MessageLookupByLibrary.simpleMessage(
      "GitHub の開発者コミュニティに参加して、問題の報告、アイデアの共有、プロジェクトへの貢献ができます。",
    ),
    "contactEmail": MessageLookupByLibrary.simpleMessage("メール"),
    "contactEmailDesc": MessageLookupByLibrary.simpleMessage(
      "ご質問、ご要望、フィードバックは support@gowind.dev までメールでお送りください。通常 1〜2 営業日以内に返信いたします。",
    ),
    "contactUs": MessageLookupByLibrary.simpleMessage("お問い合わせ"),
    "contactWebsite": MessageLookupByLibrary.simpleMessage("ウェブサイト"),
    "contactWebsiteDesc": MessageLookupByLibrary.simpleMessage(
      "最新情報、ドキュメント、コミュニティリソースは公式サイト gowind.dev をご覧ください。",
    ),
    "dark": MessageLookupByLibrary.simpleMessage("ダーク"),
    "darkMode": MessageLookupByLibrary.simpleMessage("ダークモード"),
    "daysAgo": m2,
    "disclaimer": MessageLookupByLibrary.simpleMessage("免責事項"),
    "disclaimerContent1Desc": MessageLookupByLibrary.simpleMessage(
      "本プラットフォームの情報は一般的な参考情報として提供されるものであり、内容の完全性、正確性、信頼性について保証するものではありません。この情報に基づいて行った行動の結果は、すべてご自身の責任となります。",
    ),
    "disclaimerContent1Title": MessageLookupByLibrary.simpleMessage(
      "コンテンツの正確性",
    ),
    "disclaimerContent2Desc": MessageLookupByLibrary.simpleMessage(
      "本プラットフォームには外部サイトへのリンクが含まれる場合があります。これらのサイトの内容や性質については管理できず、閲覧や利用によって生じた損害について一切の責任を負いません。",
    ),
    "disclaimerContent2Title": MessageLookupByLibrary.simpleMessage("外部リンク"),
    "disclaimerContent3Desc": MessageLookupByLibrary.simpleMessage(
      "本プラットフォームの使用に起因または関連して生じた直接的、間接的、偶発的、結果的または特別な損害について、当社は一切の責任を負いません。",
    ),
    "disclaimerContent3Title": MessageLookupByLibrary.simpleMessage("責任の制限"),
    "discover": MessageLookupByLibrary.simpleMessage("見つける"),
    "errorAccessTokenNotFound": MessageLookupByLibrary.simpleMessage(
      "アクセストークンが見つかりません",
    ),
    "errorBadGateway": MessageLookupByLibrary.simpleMessage("不正なゲートウェイです"),
    "errorBadRequest": MessageLookupByLibrary.simpleMessage("無効なリクエスト"),
    "errorConflict": MessageLookupByLibrary.simpleMessage(
      "データが競合しています。更新してもう一度お試しください",
    ),
    "errorDefault": MessageLookupByLibrary.simpleMessage(
      "操作に失敗しました。しばらくしてからもう一度お試しください。",
    ),
    "errorDeleteFailed": MessageLookupByLibrary.simpleMessage("削除に失敗しました"),
    "errorDepartmentNotFound": MessageLookupByLibrary.simpleMessage(
      "部署が見つかりません",
    ),
    "errorDownloadFailed": MessageLookupByLibrary.simpleMessage(
      "ダウンロードに失敗しました",
    ),
    "errorExpectationFailed": MessageLookupByLibrary.simpleMessage(
      "期待された条件を満たせませんでした",
    ),
    "errorFailedDependency": MessageLookupByLibrary.simpleMessage(
      "依存する操作が失敗しました",
    ),
    "errorFileNotFound": MessageLookupByLibrary.simpleMessage("ファイルが見つかりません"),
    "errorFileTooLarge": MessageLookupByLibrary.simpleMessage("ファイルが大きすぎます"),
    "errorForbidden": MessageLookupByLibrary.simpleMessage("この操作を実行する権限がありません"),
    "errorGatewayTimeout": MessageLookupByLibrary.simpleMessage(
      "ゲートウェイがタイムアウトしました",
    ),
    "errorGone": MessageLookupByLibrary.simpleMessage("リソースは利用できなくなりました"),
    "errorHttpVersionNotSupported": MessageLookupByLibrary.simpleMessage(
      "サポートされていない HTTP バージョンです",
    ),
    "errorImATeapot": MessageLookupByLibrary.simpleMessage(
      "サーバーはリクエストの処理を拒否しました",
    ),
    "errorIncorrectAccessToken": MessageLookupByLibrary.simpleMessage(
      "アクセストークンが正しくありません",
    ),
    "errorIncorrectAppSecret": MessageLookupByLibrary.simpleMessage(
      "アプリシークレットが正しくありません",
    ),
    "errorIncorrectRefreshToken": MessageLookupByLibrary.simpleMessage(
      "リフレッシュトークンが正しくありません",
    ),
    "errorInsufficientStorage": MessageLookupByLibrary.simpleMessage(
      "ストレージが不足しています",
    ),
    "errorInternalServerError": MessageLookupByLibrary.simpleMessage(
      "サーバー内部エラーです",
    ),
    "errorInvalidGrantType": MessageLookupByLibrary.simpleMessage(
      "サポートされていない認可タイプです",
    ),
    "errorInvalidPassword": MessageLookupByLibrary.simpleMessage(
      "ユーザー名またはパスワードが正しくありません",
    ),
    "errorInvalidToken": MessageLookupByLibrary.simpleMessage("無効なトークンです"),
    "errorInvalidUserid": MessageLookupByLibrary.simpleMessage("無効なユーザー ID です"),
    "errorLengthRequired": MessageLookupByLibrary.simpleMessage(
      "Content-Length ヘッダーが必要です",
    ),
    "errorLocked": MessageLookupByLibrary.simpleMessage("リソースがロックされています"),
    "errorLoopDetected": MessageLookupByLibrary.simpleMessage(
      "リクエストループを検出しました",
    ),
    "errorMethodNotAllowed": MessageLookupByLibrary.simpleMessage(
      "許可されていない HTTP メソッドです",
    ),
    "errorMisdirectedRequest": MessageLookupByLibrary.simpleMessage(
      "リクエストの宛先が誤っています",
    ),
    "errorNetworkAuthenticationRequired": MessageLookupByLibrary.simpleMessage(
      "ネットワーク認証が必要です",
    ),
    "errorNetworkConnectTimeoutError": MessageLookupByLibrary.simpleMessage(
      "ネットワーク接続がタイムアウトしました",
    ),
    "errorNetworkError": MessageLookupByLibrary.simpleMessage(
      "ネットワークエラーです。接続を確認してください。",
    ),
    "errorNetworkReadTimeoutError": MessageLookupByLibrary.simpleMessage(
      "ネットワーク読み取りがタイムアウトしました",
    ),
    "errorNotAcceptable": MessageLookupByLibrary.simpleMessage(
      "リクエストを受け入れられません",
    ),
    "errorNotExtended": MessageLookupByLibrary.simpleMessage("追加の拡張が必要です"),
    "errorNotFound": MessageLookupByLibrary.simpleMessage("リソースが見つかりません"),
    "errorNotImplemented": MessageLookupByLibrary.simpleMessage("まだ実装されていません"),
    "errorOccurred": MessageLookupByLibrary.simpleMessage("エラーが発生しました"),
    "errorOrganizationNotFound": MessageLookupByLibrary.simpleMessage(
      "組織が見つかりません",
    ),
    "errorPayloadTooLarge": MessageLookupByLibrary.simpleMessage(
      "リクエストデータが大きすぎます",
    ),
    "errorPaymentRequired": MessageLookupByLibrary.simpleMessage("支払いが必要です"),
    "errorPositionNotFound": MessageLookupByLibrary.simpleMessage("役職が見つかりません"),
    "errorPreconditionFailed": MessageLookupByLibrary.simpleMessage(
      "前提条件が満たされていません",
    ),
    "errorPreconditionRequired": MessageLookupByLibrary.simpleMessage(
      "前提条件が必要です",
    ),
    "errorProxyAuthenticationRequired": MessageLookupByLibrary.simpleMessage(
      "プロキシ認証が必要です",
    ),
    "errorRangeNotSatisfiable": MessageLookupByLibrary.simpleMessage(
      "要求された範囲を満たせません",
    ),
    "errorRefreshTokenNotFound": MessageLookupByLibrary.simpleMessage(
      "リフレッシュトークンが見つかりません",
    ),
    "errorRequestHeaderFieldsTooLarge": MessageLookupByLibrary.simpleMessage(
      "リクエストヘッダーフィールドが大きすぎます",
    ),
    "errorRequestTimeout": MessageLookupByLibrary.simpleMessage(
      "リクエストがタイムアウトしました",
    ),
    "errorRoleNotFound": MessageLookupByLibrary.simpleMessage("ロールが見つかりません"),
    "errorServiceUnavailable": MessageLookupByLibrary.simpleMessage(
      "サービスは一時的に利用できません",
    ),
    "errorTenantNotFound": MessageLookupByLibrary.simpleMessage("テナントが見つかりません"),
    "errorTimeout": MessageLookupByLibrary.simpleMessage(
      "リクエストがタイムアウトしました。しばらくしてからもう一度お試しください。",
    ),
    "errorTokenExpired": MessageLookupByLibrary.simpleMessage(
      "セッションの有効期限が切れました。再度ログインしてください",
    ),
    "errorTokenNotExist": MessageLookupByLibrary.simpleMessage("トークンが存在しません"),
    "errorTooEarly": MessageLookupByLibrary.simpleMessage("リクエストが早すぎます"),
    "errorTooManyRequests": MessageLookupByLibrary.simpleMessage(
      "リクエストが多すぎます。しばらくお待ちください",
    ),
    "errorUnauthorized": MessageLookupByLibrary.simpleMessage(
      "未ログインか、セッションの有効期限が切れています",
    ),
    "errorUnavailableForLegalReasons": MessageLookupByLibrary.simpleMessage(
      "法的な理由により利用できません",
    ),
    "errorUnprocessableEntity": MessageLookupByLibrary.simpleMessage(
      "リクエストデータを処理できません",
    ),
    "errorUnsupportedMediaType": MessageLookupByLibrary.simpleMessage(
      "サポートされていないメディアタイプです",
    ),
    "errorUpgradeRequired": MessageLookupByLibrary.simpleMessage(
      "アップグレードが必要です",
    ),
    "errorUploadFailed": MessageLookupByLibrary.simpleMessage("アップロードに失敗しました"),
    "errorUriTooLong": MessageLookupByLibrary.simpleMessage("リクエスト URI が長すぎます"),
    "errorUserFreeze": MessageLookupByLibrary.simpleMessage("このアカウントは凍結されています"),
    "errorUserNotFound": MessageLookupByLibrary.simpleMessage("ユーザーが見つかりません"),
    "errorVariantAlsoNegotiates": MessageLookupByLibrary.simpleMessage(
      "バリントネゴシエーションエラーです",
    ),
    "featureNotAvailable": MessageLookupByLibrary.simpleMessage(
      "この機能は近日公開予定です",
    ),
    "followSystem": MessageLookupByLibrary.simpleMessage("システムに従う"),
    "footerText": MessageLookupByLibrary.simpleMessage(
      "© 2026 GoWind CMS  ·  Powered by Flutter",
    ),
    "guestUser": MessageLookupByLibrary.simpleMessage("ゲスト"),
    "home": MessageLookupByLibrary.simpleMessage("ホーム"),
    "hotSearch": MessageLookupByLibrary.simpleMessage("人気の検索"),
    "hotTags": MessageLookupByLibrary.simpleMessage("人気のタグ"),
    "language": MessageLookupByLibrary.simpleMessage("言語"),
    "latestPosts": MessageLookupByLibrary.simpleMessage("最新の記事"),
    "light": MessageLookupByLibrary.simpleMessage("ライト"),
    "likes": MessageLookupByLibrary.simpleMessage("いいね"),
    "login": MessageLookupByLibrary.simpleMessage("ログイン"),
    "loginButton": MessageLookupByLibrary.simpleMessage("ログイン"),
    "loginFailed": MessageLookupByLibrary.simpleMessage(
      "ログインに失敗しました。ユーザー名とパスワードを確認してください",
    ),
    "loginForMore": MessageLookupByLibrary.simpleMessage(
      "ログインするとさらに多くの機能を利用できます",
    ),
    "loginSuccess": MessageLookupByLibrary.simpleMessage("ログインに成功しました"),
    "logout": MessageLookupByLibrary.simpleMessage("ログアウト"),
    "logoutConfirm": MessageLookupByLibrary.simpleMessage("ログアウトしますか？"),
    "manageComments": MessageLookupByLibrary.simpleMessage("投稿したコメントを管理"),
    "me": MessageLookupByLibrary.simpleMessage("マイページ"),
    "monthDay": m3,
    "myBookmarks": MessageLookupByLibrary.simpleMessage("マイブックマーク"),
    "myComments": MessageLookupByLibrary.simpleMessage("マイコメント"),
    "noBookmarks": MessageLookupByLibrary.simpleMessage("まだブックマークした記事はありません"),
    "noCommentsYet": MessageLookupByLibrary.simpleMessage("まだコメントはありません"),
    "noNewMessages": MessageLookupByLibrary.simpleMessage("新着メッセージはありません"),
    "noRelatedPosts": MessageLookupByLibrary.simpleMessage("関連記事はまだありません"),
    "noSearchResults": m4,
    "notifications": MessageLookupByLibrary.simpleMessage("通知"),
    "pageNotFound": MessageLookupByLibrary.simpleMessage("ページが見つかりません"),
    "pageNotFoundDesc": MessageLookupByLibrary.simpleMessage(
      "申し訳ありません。お探しのページは存在しないか、移動されました。",
    ),
    "password": MessageLookupByLibrary.simpleMessage("パスワード"),
    "passwordHint": MessageLookupByLibrary.simpleMessage("パスワードを入力"),
    "postsCount": m5,
    "postsCountFull": m6,
    "privacyContent1Desc": MessageLookupByLibrary.simpleMessage(
      "当社はサービス提供に必要最小限の個人情報のみを収集します。これにはメールアドレス、ユーザー名、利用設定が含まれる場合があります。当社がお客様の個人データを第三者に販売または共有することはありません。",
    ),
    "privacyContent1Title": MessageLookupByLibrary.simpleMessage("情報の収集"),
    "privacyContent2Desc": MessageLookupByLibrary.simpleMessage(
      "お客様のデータは、業界標準の暗号化技術によって当社のサーバーに安全に保存されます。データは、サービスの提供に必要な期間、または法律で求められる期間のみ保持します。",
    ),
    "privacyContent2Title": MessageLookupByLibrary.simpleMessage("データの保存"),
    "privacyContent3Desc": MessageLookupByLibrary.simpleMessage(
      "本プラットフォームを正常に機能させるために、必須の Cookie を使用しています。ユーザー体験の向上のため分析 Cookie を使用する場合があり、ブラウザの設定で無効にできます。",
    ),
    "privacyContent3Title": MessageLookupByLibrary.simpleMessage(
      "Cookie とトラッキング",
    ),
    "privacyContent4Desc": MessageLookupByLibrary.simpleMessage(
      "ご自身の個人データにいつでもアクセス、訂正、削除する権利があります。プライバシーに関するご要望は、サポートチームまでお問い合わせください。",
    ),
    "privacyContent4Title": MessageLookupByLibrary.simpleMessage("ユーザーの権利"),
    "privacyPolicy": MessageLookupByLibrary.simpleMessage("プライバシーポリシー"),
    "readPosts": MessageLookupByLibrary.simpleMessage("読んだ記事"),
    "readingStats": MessageLookupByLibrary.simpleMessage("閲覧統計"),
    "readingTime": MessageLookupByLibrary.simpleMessage("読了時間"),
    "recommend": MessageLookupByLibrary.simpleMessage("おすすめ"),
    "recommendedReading": MessageLookupByLibrary.simpleMessage("おすすめの記事"),
    "relatedArticles": MessageLookupByLibrary.simpleMessage("関連記事"),
    "relatedPostsCount": m7,
    "relatedPostsCountFull": m8,
    "relatedTags": MessageLookupByLibrary.simpleMessage("関連タグ"),
    "reply": MessageLookupByLibrary.simpleMessage("返信"),
    "search": MessageLookupByLibrary.simpleMessage("検索"),
    "searchHint": MessageLookupByLibrary.simpleMessage("記事やタグを検索..."),
    "settings": MessageLookupByLibrary.simpleMessage("設定"),
    "share": MessageLookupByLibrary.simpleMessage("共有"),
    "termsContent1Desc": MessageLookupByLibrary.simpleMessage(
      "本プラットフォームにアクセスして利用することにより、本利用規約に同意したものとみなされます。本規約のいずれかに同意できない場合、本プラットフォームをご利用になれません。",
    ),
    "termsContent1Title": MessageLookupByLibrary.simpleMessage("利用規約への同意"),
    "termsContent2Desc": MessageLookupByLibrary.simpleMessage(
      "ご自身のアカウントの機密性を維持する責任を負います。違法、有害、脅迫的、侮辱的、またはその他不適切なコンテンツを投稿しないことに同意します。",
    ),
    "termsContent2Title": MessageLookupByLibrary.simpleMessage("ユーザーの責任"),
    "termsContent3Desc": MessageLookupByLibrary.simpleMessage(
      "ユーザーは、当社のシステムへの不正アクセスを試みたり、プラットフォームの運営を妨げたり、許可なく自動化ツールを使用してデータを取得・収集したりしてはなりません。",
    ),
    "termsContent3Title": MessageLookupByLibrary.simpleMessage("禁止行為"),
    "termsContent4Desc": MessageLookupByLibrary.simpleMessage(
      "当社は本規約をいつでも変更する権利を有します。変更後もプラットフォームを継続して利用した場合、更新後の規約に同意したものとみなされます。",
    ),
    "termsContent4Title": MessageLookupByLibrary.simpleMessage("規約の変更"),
    "termsOfService": MessageLookupByLibrary.simpleMessage("利用規約"),
    "themeColor": MessageLookupByLibrary.simpleMessage("テーマカラー"),
    "themeLanguagePrefs": MessageLookupByLibrary.simpleMessage("テーマ、言語、その他の設定"),
    "today": MessageLookupByLibrary.simpleMessage("今日"),
    "username": MessageLookupByLibrary.simpleMessage("ユーザー名"),
    "usernameHint": MessageLookupByLibrary.simpleMessage("ユーザー名を入力"),
    "versionInfo": MessageLookupByLibrary.simpleMessage("バージョン情報とヘルプ"),
    "viewReadingHistory": MessageLookupByLibrary.simpleMessage("閲覧履歴を見る"),
    "views": MessageLookupByLibrary.simpleMessage("閲覧数"),
    "weeksAgo": m9,
    "welcomeBack": MessageLookupByLibrary.simpleMessage("おかえりなさい"),
    "writeComment": MessageLookupByLibrary.simpleMessage("コメントを書く..."),
    "yearMonthDay": m10,
    "yesterday": MessageLookupByLibrary.simpleMessage("昨日"),
  };
}
