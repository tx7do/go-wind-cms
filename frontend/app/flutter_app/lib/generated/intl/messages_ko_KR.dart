// DO NOT EDIT. This is code generated via package:intl/generate_localized.dart
// This is a library that provides messages for a ko_KR locale. All the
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
  String get localeName => 'ko_KR';

  static String m0(count) => "게시물 ${count}개";

  static String m1(count) => "글 ${count}개";

  static String m2(count) => "${count}개의 글을 북마크함";

  static String m3(query) => "\"${query}\"에 대한 검색 결과가 없습니다";

  static String m4(count) => "관련 글 (${count})";

  static String m5(count) => "댓글 (${count})";

  static String m6(days) => "${days}일 전";

  static String m7(weeks) => "${weeks}주 전";

  static String m8(month, day) => "${month}월 ${day}일";

  static String m9(year, month, day) => "${year}년 ${month}월 ${day}일";

  static String m10(count) => "관련 글 ${count}개";

  final messages = _notInlinedMessages(_notInlinedMessages);
  static Map<String, Function> _notInlinedMessages(_) => <String, Function>{
    "about": MessageLookupByLibrary.simpleMessage("소개"),
    "aboutFeature1Desc": MessageLookupByLibrary.simpleMessage("직관적이고 강력한 에디터로 콘텐츠를 작성, 편집 및 게시하세요"),
    "aboutFeature1Title": MessageLookupByLibrary.simpleMessage("콘텐츠 관리"),
    "aboutFeature2Desc": MessageLookupByLibrary.simpleMessage("글로벌 사용자를 손쉽게 지원하는 내장 다국어 기능"),
    "aboutFeature2Title": MessageLookupByLibrary.simpleMessage("다국어 지원"),
    "aboutFeature3Desc": MessageLookupByLibrary.simpleMessage("Web, iOS, Android 및 데스크톱 플랫폼 전반의 매끄러운 경험"),
    "aboutFeature3Title": MessageLookupByLibrary.simpleMessage("크로스 플랫폼"),
    "aboutSubtitle": MessageLookupByLibrary.simpleMessage("Go와 Flutter 기반의 모던 콘텐츠 관리 시스템"),
    "aboutTechStack": MessageLookupByLibrary.simpleMessage("기술 스택"),
    "allLoaded": MessageLookupByLibrary.simpleMessage("— 모두 불러왔습니다 —"),
    "allPosts": MessageLookupByLibrary.simpleMessage("전체 게시물"),
    "appName": MessageLookupByLibrary.simpleMessage("GoWind CMS"),
    "appearance": MessageLookupByLibrary.simpleMessage("화면 맞춤 설정"),
    "backToHome": MessageLookupByLibrary.simpleMessage("홈으로 돌아가기"),
    "bookmarkHint": MessageLookupByLibrary.simpleMessage("읽는 중 북마크 버튼을 눌러 저장하세요"),
    "bookmarkedCount": m2,
    "bookmarkedPostsLabel": MessageLookupByLibrary.simpleMessage("북마크됨"),
    "bookmarks": MessageLookupByLibrary.simpleMessage("북마크"),
    "browseCategories": MessageLookupByLibrary.simpleMessage("카테고리 둘러보기"),
    "browseHistory": MessageLookupByLibrary.simpleMessage("열람 기록"),
    "cancel": MessageLookupByLibrary.simpleMessage("취소"),
    "comments": MessageLookupByLibrary.simpleMessage("댓글"),
    "commentsCount": m5,
    "confirm": MessageLookupByLibrary.simpleMessage("확인"),
    "contactCommunity": MessageLookupByLibrary.simpleMessage("커뮤니티"),
    "contactCommunityDesc": MessageLookupByLibrary.simpleMessage("GitHub 개발자 커뮤니티에 참여하여 이슈를 제보하고 아이디어를 공유하며 프로젝트에 기여해 보세요."),
    "contactEmail": MessageLookupByLibrary.simpleMessage("이메일 / 휴대폰 번호"),
    "contactEmailDesc": MessageLookupByLibrary.simpleMessage("질문, 제안 또는 피드백이 있으시면 support@gowind.dev로 이메일을 보내주세요. 보통 영업일 기준 1~2일 이내에 답변드립니다."),
    "contactUs": MessageLookupByLibrary.simpleMessage("문의하기"),
    "contactWebsite": MessageLookupByLibrary.simpleMessage("웹사이트"),
    "contactWebsiteDesc": MessageLookupByLibrary.simpleMessage("최신 업데이트, 문서 및 커뮤니티 리소스를 보려면 공식 웹사이트 gowind.dev를 방문하세요."),
    "dark": MessageLookupByLibrary.simpleMessage("다크"),
    "darkMode": MessageLookupByLibrary.simpleMessage("다크 모드"),
    "daysAgo": m6,
    "disclaimer": MessageLookupByLibrary.simpleMessage("면책 조항"),
    "disclaimerContent1Desc": MessageLookupByLibrary.simpleMessage("본 플랫폼에 제공된 정보는 일반적인 정보 제공 목적만을 위한 것입니다. 당사는 콘텐츠의 완전성, 정확성 또는 신뢰성에 대해 어떠한 보증도 하지 않습니다. 해당 정보를 바탕으로 취하는 모든 행동에 대한 책임은 전적으로 귀하에게 있습니다."),
    "disclaimerContent1Title": MessageLookupByLibrary.simpleMessage("콘텐츠 정확성"),
    "disclaimerContent2Desc": MessageLookupByLibrary.simpleMessage("본 플랫폼에는 외부 웹사이트로 연결되는 링크가 포함될 수 있습니다. 당사는 해당 사이트의 콘텐츠와 성격에 대해 통제권이 없으며, 이를 탐색하거나 사용함으로써 발생하는 어떠한 손해에 대해서도 책임을 지지 않습니다."),
    "disclaimerContent2Title": MessageLookupByLibrary.simpleMessage("외부 링크"),
    "disclaimerContent3Desc": MessageLookupByLibrary.simpleMessage("당사는 본 플랫폼의 사용으로 인해 또는 이와 관련하여 발생하는 어떠한 직접적, 간접적, 부수적, 결과적 또는 특별 손해에 대해서도 책임을 지지 않습니다."),
    "disclaimerContent3Title": MessageLookupByLibrary.simpleMessage("책임의 제한"),
    "discover": MessageLookupByLibrary.simpleMessage("발견"),
    "errorAccessTokenNotFound": MessageLookupByLibrary.simpleMessage("액세스 토큰이 존재하지 않습니다"),
    "errorBadGateway": MessageLookupByLibrary.simpleMessage("게이트웨이 오류"),
    "errorBadRequest": MessageLookupByLibrary.simpleMessage("잘못된 요청입니다"),
    "errorConflict": MessageLookupByLibrary.simpleMessage("데이터 충돌이 발생했습니다. 새로고침 후 다시 시도하세요"),
    "errorDefault": MessageLookupByLibrary.simpleMessage("작업에 실패했습니다. 잠시 후 다시 시도해 주세요."),
    "errorDeleteFailed": MessageLookupByLibrary.simpleMessage("삭제 실패"),
    "errorDepartmentNotFound": MessageLookupByLibrary.simpleMessage("부서가 존재하지 않습니다"),
    "errorDownloadFailed": MessageLookupByLibrary.simpleMessage("다운로드에 실패했습니다"),
    "errorExpectationFailed": MessageLookupByLibrary.simpleMessage("기대 조건 실패"),
    "errorFailedDependency": MessageLookupByLibrary.simpleMessage("종속 작업에 실패했습니다"),
    "errorFileNotFound": MessageLookupByLibrary.simpleMessage("파일이 존재하지 않습니다"),
    "errorFileTooLarge": MessageLookupByLibrary.simpleMessage("파일이 너무 큽니다"),
    "errorForbidden": MessageLookupByLibrary.simpleMessage("이 작업을 수행할 권한이 없습니다"),
    "errorGatewayTimeout": MessageLookupByLibrary.simpleMessage("게이트웨이 시간이 초과되었습니다"),
    "errorGone": MessageLookupByLibrary.simpleMessage("리소스를 더 이상 사용할 수 없습니다"),
    "errorHttpVersionNotSupported": MessageLookupByLibrary.simpleMessage("지원되지 않는 HTTP 버전입니다"),
    "errorImATeapot": MessageLookupByLibrary.simpleMessage("서버가 요청 처리를 거부했습니다"),
    "errorIncorrectAccessToken": MessageLookupByLibrary.simpleMessage("액세스 토큰이 올바르지 않습니다"),
    "errorIncorrectAppSecret": MessageLookupByLibrary.simpleMessage("앱 시크릿이 올바르지 않습니다"),
    "errorIncorrectRefreshToken": MessageLookupByLibrary.simpleMessage("리프레시 토큰이 올바르지 않습니다"),
    "errorInsufficientStorage": MessageLookupByLibrary.simpleMessage("저장 공간이 부족합니다"),
    "errorInternalServerError": MessageLookupByLibrary.simpleMessage("내부 서버 오류"),
    "errorInvalidGrantType": MessageLookupByLibrary.simpleMessage("지원되지 않는 인증 유형입니다"),
    "errorInvalidPassword": MessageLookupByLibrary.simpleMessage("사용자 이름 또는 비밀번호가 올바르지 않습니다"),
    "errorInvalidToken": MessageLookupByLibrary.simpleMessage("유효하지 않은 토큰"),
    "errorInvalidUserid": MessageLookupByLibrary.simpleMessage("유효하지 않은 사용자 ID"),
    "errorLengthRequired": MessageLookupByLibrary.simpleMessage("Content-Length 헤더가 필요합니다"),
    "errorLocked": MessageLookupByLibrary.simpleMessage("리소스가 잠겨 있습니다"),
    "errorLoopDetected": MessageLookupByLibrary.simpleMessage("요청 루프가 감지되었습니다"),
    "errorMethodNotAllowed": MessageLookupByLibrary.simpleMessage("허용되지 않는 HTTP 메서드입니다"),
    "errorMisdirectedRequest": MessageLookupByLibrary.simpleMessage("요청이 잘못 라우팅되었습니다"),
    "errorNetworkAuthenticationRequired": MessageLookupByLibrary.simpleMessage("네트워크 인증이 필요합니다"),
    "errorNetworkConnectTimeoutError": MessageLookupByLibrary.simpleMessage("네트워크 연결 시간이 초과되었습니다"),
    "errorNetworkError": MessageLookupByLibrary.simpleMessage("네트워크 오류가 발생했습니다. 연결 상태를 확인해 주세요."),
    "errorNetworkReadTimeoutError": MessageLookupByLibrary.simpleMessage("네트워크 읽기 시간이 초과되었습니다"),
    "errorNotAcceptable": MessageLookupByLibrary.simpleMessage("수락할 수 없는 요청입니다"),
    "errorNotExtended": MessageLookupByLibrary.simpleMessage("추가 확장이 필요합니다"),
    "errorNotFound": MessageLookupByLibrary.simpleMessage("요청한 리소스가 존재하지 않습니다"),
    "errorNotImplemented": MessageLookupByLibrary.simpleMessage("아직 구현되지 않았습니다"),
    "errorOccurred": MessageLookupByLibrary.simpleMessage("오류가 발생했습니다!"),
    "errorOrganizationNotFound": MessageLookupByLibrary.simpleMessage("조직이 존재하지 않습니다"),
    "errorPayloadTooLarge": MessageLookupByLibrary.simpleMessage("요청 페이로드가 너무 큽니다"),
    "errorPaymentRequired": MessageLookupByLibrary.simpleMessage("결제가 필요합니다"),
    "errorPositionNotFound": MessageLookupByLibrary.simpleMessage("직위가 존재하지 않습니다"),
    "errorPreconditionFailed": MessageLookupByLibrary.simpleMessage("사전 조건 실패"),
    "errorPreconditionRequired": MessageLookupByLibrary.simpleMessage("사전 조건이 필요합니다"),
    "errorProxyAuthenticationRequired": MessageLookupByLibrary.simpleMessage("프록시 인증이 필요합니다"),
    "errorRangeNotSatisfiable": MessageLookupByLibrary.simpleMessage("요청한 범위를 충족할 수 없습니다"),
    "errorRefreshTokenNotFound": MessageLookupByLibrary.simpleMessage("리프레시 토큰이 존재하지 않습니다"),
    "errorRequestHeaderFieldsTooLarge": MessageLookupByLibrary.simpleMessage("요청 헤더가 너무 큽니다"),
    "errorRequestTimeout": MessageLookupByLibrary.simpleMessage("요청 시간이 초과되었습니다"),
    "errorRoleNotFound": MessageLookupByLibrary.simpleMessage("역할이 존재하지 않습니다"),
    "errorServiceUnavailable": MessageLookupByLibrary.simpleMessage("서비스를 일시적으로 사용할 수 없습니다"),
    "errorTenantNotFound": MessageLookupByLibrary.simpleMessage("테넌트가 존재하지 않습니다"),
    "errorTimeout": MessageLookupByLibrary.simpleMessage("요청 시간이 초과되었습니다. 잠시 후 다시 시도해 주세요."),
    "errorTokenExpired": MessageLookupByLibrary.simpleMessage("세션이 만료되었습니다. 다시 로그인하세요"),
    "errorTokenNotExist": MessageLookupByLibrary.simpleMessage("토큰이 존재하지 않습니다"),
    "errorTooEarly": MessageLookupByLibrary.simpleMessage("요청이 너무 일찍 전송되었습니다"),
    "errorTooManyRequests": MessageLookupByLibrary.simpleMessage("요청이 너무 많습니다. 잠시 후 다시 시도하세요"),
    "errorUnauthorized": MessageLookupByLibrary.simpleMessage("로그인되지 않았거나 세션이 만료되었습니다"),
    "errorUnavailableForLegalReasons": MessageLookupByLibrary.simpleMessage("법적 사유로 이용할 수 없습니다"),
    "errorUnprocessableEntity": MessageLookupByLibrary.simpleMessage("요청 데이터를 처리할 수 없습니다"),
    "errorUnsupportedMediaType": MessageLookupByLibrary.simpleMessage("지원하지 않는 미디어 유형"),
    "errorUpgradeRequired": MessageLookupByLibrary.simpleMessage("업그레이드가 필요합니다"),
    "errorUploadFailed": MessageLookupByLibrary.simpleMessage("업로드에 실패했습니다"),
    "errorUriTooLong": MessageLookupByLibrary.simpleMessage("요청 URI가 너무 깁니다"),
    "errorUserFreeze": MessageLookupByLibrary.simpleMessage("이 계정은 정지되었습니다"),
    "errorUserNotFound": MessageLookupByLibrary.simpleMessage("사용자가 존재하지 않습니다"),
    "errorVariantAlsoNegotiates": MessageLookupByLibrary.simpleMessage("배리언트 협상 오류"),
    "featureNotAvailable": MessageLookupByLibrary.simpleMessage("이 기능은 곧 제공될 예정입니다"),
    "followSystem": MessageLookupByLibrary.simpleMessage("시스템 관리"),
    "footerText": MessageLookupByLibrary.simpleMessage("© 2026 GoWind CMS  ·  Powered by Flutter"),
    "guestUser": MessageLookupByLibrary.simpleMessage("게스트"),
    "home": MessageLookupByLibrary.simpleMessage("홈"),
    "hotSearch": MessageLookupByLibrary.simpleMessage("인기 검색어"),
    "hotTags": MessageLookupByLibrary.simpleMessage("인기 태그"),
    "language": MessageLookupByLibrary.simpleMessage("스크립트 언어"),
    "latestPosts": MessageLookupByLibrary.simpleMessage("최신 게시물"),
    "light": MessageLookupByLibrary.simpleMessage("라이트"),
    "likes": MessageLookupByLibrary.simpleMessage("좋아요"),
    "login": MessageLookupByLibrary.simpleMessage("로그인"),
    "loginButton": MessageLookupByLibrary.simpleMessage("로그인"),
    "loginFailed": MessageLookupByLibrary.simpleMessage("로그인에 실패했습니다. 아이디와 비밀번호를 확인해 주세요"),
    "loginForMore": MessageLookupByLibrary.simpleMessage("더 많은 기능을 이용하려면 로그인하세요"),
    "loginSuccess": MessageLookupByLibrary.simpleMessage("로그인 성공"),
    "logout": MessageLookupByLibrary.simpleMessage("로그아웃"),
    "logoutConfirm": MessageLookupByLibrary.simpleMessage("로그아웃하시겠습니까?"),
    "manageComments": MessageLookupByLibrary.simpleMessage("내 댓글 관리"),
    "me": MessageLookupByLibrary.simpleMessage("나"),
    "monthDay": m8,
    "myBookmarks": MessageLookupByLibrary.simpleMessage("내 북마크"),
    "myComments": MessageLookupByLibrary.simpleMessage("내 댓글"),
    "noBookmarks": MessageLookupByLibrary.simpleMessage("북마크한 글이 아직 없습니다"),
    "noCommentsYet": MessageLookupByLibrary.simpleMessage("아직 댓글이 없습니다"),
    "noNewMessages": MessageLookupByLibrary.simpleMessage("새 메시지가 없습니다"),
    "noRelatedPosts": MessageLookupByLibrary.simpleMessage("관련 글이 아직 없습니다"),
    "noSearchResults": m3,
    "notifications": MessageLookupByLibrary.simpleMessage("알림 관리"),
    "pageNotFound": MessageLookupByLibrary.simpleMessage("페이지를 찾을 수 없습니다"),
    "pageNotFoundDesc": MessageLookupByLibrary.simpleMessage("죄송합니다. 찾고 계신 페이지가 존재하지 않거나 이동되었습니다."),
    "password": MessageLookupByLibrary.simpleMessage("비밀번호"),
    "passwordHint": MessageLookupByLibrary.simpleMessage("비밀번호를 입력하세요"),
    "postsCount": m0,
    "postsCountFull": m1,
    "privacyContent1Desc": MessageLookupByLibrary.simpleMessage("당사는 서비스 제공에 필요한 최소한의 개인정보만 수집합니다. 여기에는 이메일 주소, 아이디 및 사용 환경설정이 포함될 수 있습니다. 당사는 귀하의 개인 데이터를 제3자에게 판매하거나 공유하지 않습니다."),
    "privacyContent1Title": MessageLookupByLibrary.simpleMessage("정보 수집"),
    "privacyContent2Desc": MessageLookupByLibrary.simpleMessage("귀하의 데이터는 업계 표준 암호화로 당사 서버에 안전하게 저장됩니다. 당사는 서비스 제공에 필요한 기간 또는 법령이 요구하는 기간 동안만 데이터를 보관합니다."),
    "privacyContent2Title": MessageLookupByLibrary.simpleMessage("데이터 저장소"),
    "privacyContent3Desc": MessageLookupByLibrary.simpleMessage("당사는 플랫폼의 정상적인 작동을 위해 필수 쿠키를 사용합니다. 사용자 경험 개선을 위해 분석 쿠키가 사용될 수 있으며, 브라우저 설정에서 비활성화할 수 있습니다."),
    "privacyContent3Title": MessageLookupByLibrary.simpleMessage("쿠키 및 추적"),
    "privacyContent4Desc": MessageLookupByLibrary.simpleMessage("귀하는 언제든지 자신의 개인 데이터에 접근, 수정 또는 삭제할 권리가 있습니다. 개인정보 관련 요청은 지원팀에 문의해 주세요."),
    "privacyContent4Title": MessageLookupByLibrary.simpleMessage("귀하의 권리"),
    "privacyPolicy": MessageLookupByLibrary.simpleMessage("개인정보 처리방침"),
    "readPosts": MessageLookupByLibrary.simpleMessage("읽은 글"),
    "readingStats": MessageLookupByLibrary.simpleMessage("읽기 통계"),
    "readingTime": MessageLookupByLibrary.simpleMessage("읽는 시간"),
    "recommend": MessageLookupByLibrary.simpleMessage("추천"),
    "recommendedReading": MessageLookupByLibrary.simpleMessage("추천 읽을거리"),
    "relatedArticles": MessageLookupByLibrary.simpleMessage("관련 글"),
    "relatedPostsCount": m4,
    "relatedPostsCountFull": m10,
    "relatedTags": MessageLookupByLibrary.simpleMessage("관련 태그"),
    "reply": MessageLookupByLibrary.simpleMessage("답글"),
    "search": MessageLookupByLibrary.simpleMessage("검색"),
    "searchHint": MessageLookupByLibrary.simpleMessage("글, 태그 검색..."),
    "settings": MessageLookupByLibrary.simpleMessage("설정"),
    "share": MessageLookupByLibrary.simpleMessage("공유"),
    "termsContent1Desc": MessageLookupByLibrary.simpleMessage("본 플랫폼에 접속하여 이용함으로써 귀하는 본 이용약관에 동의하게 됩니다. 약관의 일부라도 동의하지 않는 경우 플랫폼을 이용할 수 없습니다."),
    "termsContent1Title": MessageLookupByLibrary.simpleMessage("약관 동의"),
    "termsContent2Desc": MessageLookupByLibrary.simpleMessage("귀하는 계정의 기밀을 유지할 책임이 있습니다. 불법적이거나 유해하거나 위협적이거나 모욕적이거나 기타 부적절한 콘텐츠를 게시하지 않을 것에 동의합니다."),
    "termsContent2Title": MessageLookupByLibrary.simpleMessage("사용자 책임"),
    "termsContent3Desc": MessageLookupByLibrary.simpleMessage("사용자는 당사 시스템에 무단 접근을 시도하거나 플랫폼 운영을 방해하거나 허가 없이 자동화 도구를 사용하여 데이터를 수집·스크래핑해서는 안 됩니다."),
    "termsContent3Title": MessageLookupByLibrary.simpleMessage("금지된 활동"),
    "termsContent4Desc": MessageLookupByLibrary.simpleMessage("당사는 언제든지 본 약관을 수정할 권리를 보유합니다. 변경 후에도 플랫폼을 계속 사용하면 업데이트된 약관에 동의한 것으로 간주됩니다."),
    "termsContent4Title": MessageLookupByLibrary.simpleMessage("약관 변경"),
    "termsOfService": MessageLookupByLibrary.simpleMessage("이용약관"),
    "themeColor": MessageLookupByLibrary.simpleMessage("테마 색상"),
    "themeLanguagePrefs": MessageLookupByLibrary.simpleMessage("테마, 언어 및 환경설정"),
    "today": MessageLookupByLibrary.simpleMessage("오늘"),
    "username": MessageLookupByLibrary.simpleMessage("사용자 이름"),
    "usernameHint": MessageLookupByLibrary.simpleMessage("사용자 이름을 입력하세요"),
    "versionInfo": MessageLookupByLibrary.simpleMessage("버전 정보 및 도움말"),
    "viewReadingHistory": MessageLookupByLibrary.simpleMessage("읽기 기록 보기"),
    "views": MessageLookupByLibrary.simpleMessage("조회수"),
    "weeksAgo": m7,
    "welcomeBack": MessageLookupByLibrary.simpleMessage("다시 오신 것을 환영합니다"),
    "writeComment": MessageLookupByLibrary.simpleMessage("댓글을 작성하세요..."),
    "yearMonthDay": m9,
    "yesterday": MessageLookupByLibrary.simpleMessage("어제"),
  };
}
