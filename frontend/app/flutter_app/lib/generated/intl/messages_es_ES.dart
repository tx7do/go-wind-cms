// DO NOT EDIT. This is code generated via package:intl/generate_localized.dart
// This is a library that provides messages for a es_ES locale. All the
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
  String get localeName => 'es_ES';

  static String m0(count) => "${count} artículos guardados";

  static String m1(count) => "Comentarios (${count})";

  static String m2(days) => "hace ${days} días";

  static String m3(month, day) => "${day}/${month}";

  static String m4(query) => "No se encontraron resultados para «${query}»";

  static String m5(count) => "${count} publicaciones";

  static String m6(count) => "${count} artículos";

  static String m7(count) => "Artículos relacionados (${count})";

  static String m8(count) => "${count} artículos relacionados";

  static String m9(weeks) => "hace ${weeks} semanas";

  static String m10(year, month, day) => "${day}/${month}/${year}";

  final messages = _notInlinedMessages(_notInlinedMessages);
  static Map<String, Function> _notInlinedMessages(_) => <String, Function>{
    "about": MessageLookupByLibrary.simpleMessage("Acerca de"),
    "aboutFeature1Desc": MessageLookupByLibrary.simpleMessage(
      "Crea, edita y publica contenido con un editor intuitivo y potente",
    ),
    "aboutFeature1Title": MessageLookupByLibrary.simpleMessage(
      "Gestión de contenidos",
    ),
    "aboutFeature2Desc": MessageLookupByLibrary.simpleMessage(
      "Internacionalización integrada para llegar a una audiencia global sin esfuerzo",
    ),
    "aboutFeature2Title": MessageLookupByLibrary.simpleMessage(
      "Soporte multilingüe",
    ),
    "aboutFeature3Desc": MessageLookupByLibrary.simpleMessage(
      "Experiencia fluida en web, iOS, Android y escritorio",
    ),
    "aboutFeature3Title": MessageLookupByLibrary.simpleMessage(
      "Multiplataforma",
    ),
    "aboutSubtitle": MessageLookupByLibrary.simpleMessage(
      "Un sistema moderno de gestión de contenidos impulsado por Go y Flutter",
    ),
    "aboutTechStack": MessageLookupByLibrary.simpleMessage(
      "Tecnologías utilizadas",
    ),
    "allLoaded": MessageLookupByLibrary.simpleMessage("— Todo cargado —"),
    "allPosts": MessageLookupByLibrary.simpleMessage("Todos los artículos"),
    "appName": MessageLookupByLibrary.simpleMessage("GoWind CMS"),
    "appearance": MessageLookupByLibrary.simpleMessage("Apariencia"),
    "backToHome": MessageLookupByLibrary.simpleMessage("Volver al inicio"),
    "bookmarkHint": MessageLookupByLibrary.simpleMessage(
      "Toca el botón de guardado mientras lees para guardar un artículo",
    ),
    "bookmarkedCount": m0,
    "bookmarkedPostsLabel": MessageLookupByLibrary.simpleMessage("Guardados"),
    "bookmarks": MessageLookupByLibrary.simpleMessage("Guardados"),
    "browseCategories": MessageLookupByLibrary.simpleMessage(
      "Explorar categorías",
    ),
    "browseHistory": MessageLookupByLibrary.simpleMessage(
      "Historial de navegación",
    ),
    "cancel": MessageLookupByLibrary.simpleMessage("Cancelar"),
    "comments": MessageLookupByLibrary.simpleMessage("Comentarios"),
    "commentsCount": m1,
    "confirm": MessageLookupByLibrary.simpleMessage("Confirmar"),
    "contactCommunity": MessageLookupByLibrary.simpleMessage("Comunidad"),
    "contactCommunityDesc": MessageLookupByLibrary.simpleMessage(
      "Únete a nuestra comunidad de desarrolladores en GitHub para informar de problemas, compartir ideas y contribuir al proyecto.",
    ),
    "contactEmail": MessageLookupByLibrary.simpleMessage("Correo electrónico"),
    "contactEmailDesc": MessageLookupByLibrary.simpleMessage(
      "Puedes escribirnos a support@gowind.dev para cualquier pregunta, sugerencia o comentario. Solemos responder en 1-2 días laborables.",
    ),
    "contactUs": MessageLookupByLibrary.simpleMessage("Contacto"),
    "contactWebsite": MessageLookupByLibrary.simpleMessage("Sitio web"),
    "contactWebsiteDesc": MessageLookupByLibrary.simpleMessage(
      "Visita nuestro sitio web oficial gowind.dev para conocer las novedades, la documentación y los recursos de la comunidad.",
    ),
    "dark": MessageLookupByLibrary.simpleMessage("Oscuro"),
    "darkMode": MessageLookupByLibrary.simpleMessage("Modo oscuro"),
    "daysAgo": m2,
    "disclaimer": MessageLookupByLibrary.simpleMessage("Aviso legal"),
    "disclaimerContent1Desc": MessageLookupByLibrary.simpleMessage(
      "La información proporcionada en esta plataforma tiene fines exclusivamente informativos. No garantizamos la integridad, exactitud ni fiabilidad del contenido. Cualquier acción que realices basándote en esta información es estrictamente bajo tu propio riesgo.",
    ),
    "disclaimerContent1Title": MessageLookupByLibrary.simpleMessage(
      "Precisión del contenido",
    ),
    "disclaimerContent2Desc": MessageLookupByLibrary.simpleMessage(
      "Esta plataforma puede contener enlaces a sitios web externos. No tenemos control sobre el contenido ni la naturaleza de estos sitios y no nos hacemos responsables de los daños derivados de navegarlos o utilizarlos.",
    ),
    "disclaimerContent2Title": MessageLookupByLibrary.simpleMessage(
      "Enlaces externos",
    ),
    "disclaimerContent3Desc": MessageLookupByLibrary.simpleMessage(
      "En ningún caso seremos responsables de los daños directos, indirectos, incidentales, consecuentes o especiales que se deriven del uso de esta plataforma o estén relacionados con él.",
    ),
    "disclaimerContent3Title": MessageLookupByLibrary.simpleMessage(
      "Limitación de responsabilidad",
    ),
    "discover": MessageLookupByLibrary.simpleMessage("Explorar"),
    "errorAccessTokenNotFound": MessageLookupByLibrary.simpleMessage(
      "Token de acceso no encontrado",
    ),
    "errorBadGateway": MessageLookupByLibrary.simpleMessage(
      "Puerta de enlace incorrecta",
    ),
    "errorBadRequest": MessageLookupByLibrary.simpleMessage(
      "Solicitud no válida",
    ),
    "errorConflict": MessageLookupByLibrary.simpleMessage(
      "Conflicto de datos. Actualiza e inténtalo de nuevo",
    ),
    "errorDefault": MessageLookupByLibrary.simpleMessage(
      "La operación ha fallado. Inténtalo de nuevo más tarde.",
    ),
    "errorDeleteFailed": MessageLookupByLibrary.simpleMessage(
      "Error al eliminar",
    ),
    "errorDepartmentNotFound": MessageLookupByLibrary.simpleMessage(
      "Departamento no encontrado",
    ),
    "errorDownloadFailed": MessageLookupByLibrary.simpleMessage(
      "Error al descargar",
    ),
    "errorExpectationFailed": MessageLookupByLibrary.simpleMessage(
      "Error de expectativa",
    ),
    "errorFailedDependency": MessageLookupByLibrary.simpleMessage(
      "La operación dependiente ha fallado",
    ),
    "errorFileNotFound": MessageLookupByLibrary.simpleMessage(
      "Archivo no encontrado",
    ),
    "errorFileTooLarge": MessageLookupByLibrary.simpleMessage(
      "El archivo es demasiado grande",
    ),
    "errorForbidden": MessageLookupByLibrary.simpleMessage(
      "No tienes permiso para realizar esta acción",
    ),
    "errorGatewayTimeout": MessageLookupByLibrary.simpleMessage(
      "Tiempo de espera de la puerta de enlace agotado",
    ),
    "errorGone": MessageLookupByLibrary.simpleMessage(
      "El recurso ya no está disponible",
    ),
    "errorHttpVersionNotSupported": MessageLookupByLibrary.simpleMessage(
      "Versión de HTTP no compatible",
    ),
    "errorImATeapot": MessageLookupByLibrary.simpleMessage(
      "El servidor se negó a procesar la solicitud",
    ),
    "errorIncorrectAccessToken": MessageLookupByLibrary.simpleMessage(
      "Token de acceso incorrecto",
    ),
    "errorIncorrectAppSecret": MessageLookupByLibrary.simpleMessage(
      "Secreto de aplicación incorrecto",
    ),
    "errorIncorrectRefreshToken": MessageLookupByLibrary.simpleMessage(
      "Token de actualización incorrecto",
    ),
    "errorInsufficientStorage": MessageLookupByLibrary.simpleMessage(
      "Almacenamiento insuficiente",
    ),
    "errorInternalServerError": MessageLookupByLibrary.simpleMessage(
      "Error interno del servidor",
    ),
    "errorInvalidGrantType": MessageLookupByLibrary.simpleMessage(
      "Tipo de autorización no compatible",
    ),
    "errorInvalidPassword": MessageLookupByLibrary.simpleMessage(
      "Nombre de usuario o contraseña incorrectos",
    ),
    "errorInvalidToken": MessageLookupByLibrary.simpleMessage(
      "Token no válido",
    ),
    "errorInvalidUserid": MessageLookupByLibrary.simpleMessage(
      "ID de usuario no válido",
    ),
    "errorLengthRequired": MessageLookupByLibrary.simpleMessage(
      "Se requiere la cabecera Content-Length",
    ),
    "errorLocked": MessageLookupByLibrary.simpleMessage(
      "El recurso está bloqueado",
    ),
    "errorLoopDetected": MessageLookupByLibrary.simpleMessage(
      "Bucle de solicitud detectado",
    ),
    "errorMethodNotAllowed": MessageLookupByLibrary.simpleMessage(
      "Método HTTP no permitido",
    ),
    "errorMisdirectedRequest": MessageLookupByLibrary.simpleMessage(
      "Solicitud mal dirigida",
    ),
    "errorNetworkAuthenticationRequired": MessageLookupByLibrary.simpleMessage(
      "Se requiere autenticación de red",
    ),
    "errorNetworkConnectTimeoutError": MessageLookupByLibrary.simpleMessage(
      "Tiempo de espera de conexión de red agotado",
    ),
    "errorNetworkError": MessageLookupByLibrary.simpleMessage(
      "Error de red. Comprueba tu conexión.",
    ),
    "errorNetworkReadTimeoutError": MessageLookupByLibrary.simpleMessage(
      "Tiempo de espera de lectura de red agotado",
    ),
    "errorNotAcceptable": MessageLookupByLibrary.simpleMessage(
      "Solicitud no aceptable",
    ),
    "errorNotExtended": MessageLookupByLibrary.simpleMessage(
      "Se requieren extensiones adicionales",
    ),
    "errorNotFound": MessageLookupByLibrary.simpleMessage(
      "Recurso no encontrado",
    ),
    "errorNotImplemented": MessageLookupByLibrary.simpleMessage(
      "Aún no implementado",
    ),
    "errorOccurred": MessageLookupByLibrary.simpleMessage(
      "¡Se ha producido un error!",
    ),
    "errorOrganizationNotFound": MessageLookupByLibrary.simpleMessage(
      "Organización no encontrada",
    ),
    "errorPayloadTooLarge": MessageLookupByLibrary.simpleMessage(
      "Los datos de la solicitud son demasiado grandes",
    ),
    "errorPaymentRequired": MessageLookupByLibrary.simpleMessage(
      "Se requiere pago",
    ),
    "errorPositionNotFound": MessageLookupByLibrary.simpleMessage(
      "Puesto no encontrado",
    ),
    "errorPreconditionFailed": MessageLookupByLibrary.simpleMessage(
      "Error de condición previa",
    ),
    "errorPreconditionRequired": MessageLookupByLibrary.simpleMessage(
      "Se requiere una condición previa",
    ),
    "errorProxyAuthenticationRequired": MessageLookupByLibrary.simpleMessage(
      "Se requiere autenticación de proxy",
    ),
    "errorRangeNotSatisfiable": MessageLookupByLibrary.simpleMessage(
      "El rango solicitado no se puede satisfacer",
    ),
    "errorRefreshTokenNotFound": MessageLookupByLibrary.simpleMessage(
      "Token de actualización no encontrado",
    ),
    "errorRequestHeaderFieldsTooLarge": MessageLookupByLibrary.simpleMessage(
      "Los campos de cabecera de la solicitud son demasiado grandes",
    ),
    "errorRequestTimeout": MessageLookupByLibrary.simpleMessage(
      "La solicitud ha caducado",
    ),
    "errorRoleNotFound": MessageLookupByLibrary.simpleMessage(
      "Rol no encontrado",
    ),
    "errorServiceUnavailable": MessageLookupByLibrary.simpleMessage(
      "Servicio temporalmente no disponible",
    ),
    "errorTenantNotFound": MessageLookupByLibrary.simpleMessage(
      "Inquilino no encontrado",
    ),
    "errorTimeout": MessageLookupByLibrary.simpleMessage(
      "La solicitud ha caducado. Inténtalo de nuevo más tarde.",
    ),
    "errorTokenExpired": MessageLookupByLibrary.simpleMessage(
      "La sesión ha caducado. Inicia sesión de nuevo",
    ),
    "errorTokenNotExist": MessageLookupByLibrary.simpleMessage(
      "El token no existe",
    ),
    "errorTooEarly": MessageLookupByLibrary.simpleMessage(
      "Solicitud enviada demasiado pronto",
    ),
    "errorTooManyRequests": MessageLookupByLibrary.simpleMessage(
      "Demasiadas solicitudes. Reduce la frecuencia",
    ),
    "errorUnauthorized": MessageLookupByLibrary.simpleMessage(
      "No has iniciado sesión o la sesión ha caducado",
    ),
    "errorUnavailableForLegalReasons": MessageLookupByLibrary.simpleMessage(
      "No disponible por motivos legales",
    ),
    "errorUnprocessableEntity": MessageLookupByLibrary.simpleMessage(
      "No se pueden procesar los datos de la solicitud",
    ),
    "errorUnsupportedMediaType": MessageLookupByLibrary.simpleMessage(
      "Tipo de medio no compatible",
    ),
    "errorUpgradeRequired": MessageLookupByLibrary.simpleMessage(
      "Se requiere actualización",
    ),
    "errorUploadFailed": MessageLookupByLibrary.simpleMessage("Error al subir"),
    "errorUriTooLong": MessageLookupByLibrary.simpleMessage(
      "El URI de la solicitud es demasiado largo",
    ),
    "errorUserFreeze": MessageLookupByLibrary.simpleMessage(
      "Esta cuenta ha sido suspendida",
    ),
    "errorUserNotFound": MessageLookupByLibrary.simpleMessage(
      "Usuario no encontrado",
    ),
    "errorVariantAlsoNegotiates": MessageLookupByLibrary.simpleMessage(
      "Error de negociación de variante",
    ),
    "featureNotAvailable": MessageLookupByLibrary.simpleMessage(
      "Esta función estará disponible próximamente",
    ),
    "followSystem": MessageLookupByLibrary.simpleMessage("Sistema"),
    "footerText": MessageLookupByLibrary.simpleMessage(
      "© 2026 GoWind CMS  ·  Powered by Flutter",
    ),
    "guestUser": MessageLookupByLibrary.simpleMessage("Invitado"),
    "home": MessageLookupByLibrary.simpleMessage("Inicio"),
    "hotSearch": MessageLookupByLibrary.simpleMessage("Búsquedas populares"),
    "hotTags": MessageLookupByLibrary.simpleMessage("Etiquetas populares"),
    "language": MessageLookupByLibrary.simpleMessage("Idioma"),
    "latestPosts": MessageLookupByLibrary.simpleMessage("Artículos recientes"),
    "light": MessageLookupByLibrary.simpleMessage("Claro"),
    "likes": MessageLookupByLibrary.simpleMessage("Me gusta"),
    "login": MessageLookupByLibrary.simpleMessage("Iniciar sesión"),
    "loginButton": MessageLookupByLibrary.simpleMessage("Iniciar sesión"),
    "loginFailed": MessageLookupByLibrary.simpleMessage(
      "Error al iniciar sesión, comprueba tu nombre de usuario y contraseña",
    ),
    "loginForMore": MessageLookupByLibrary.simpleMessage(
      "Inicia sesión para acceder a más funciones",
    ),
    "loginSuccess": MessageLookupByLibrary.simpleMessage(
      "Sesión iniciada correctamente",
    ),
    "logout": MessageLookupByLibrary.simpleMessage("Cerrar sesión"),
    "logoutConfirm": MessageLookupByLibrary.simpleMessage(
      "¿Seguro que quieres cerrar sesión?",
    ),
    "manageComments": MessageLookupByLibrary.simpleMessage(
      "Gestiona tus comentarios",
    ),
    "me": MessageLookupByLibrary.simpleMessage("Perfil"),
    "monthDay": m3,
    "myBookmarks": MessageLookupByLibrary.simpleMessage("Mis guardados"),
    "myComments": MessageLookupByLibrary.simpleMessage("Mis comentarios"),
    "noBookmarks": MessageLookupByLibrary.simpleMessage(
      "Aún no hay artículos guardados",
    ),
    "noCommentsYet": MessageLookupByLibrary.simpleMessage(
      "Aún no hay comentarios",
    ),
    "noNewMessages": MessageLookupByLibrary.simpleMessage(
      "No hay mensajes nuevos",
    ),
    "noRelatedPosts": MessageLookupByLibrary.simpleMessage(
      "Aún no hay artículos relacionados",
    ),
    "noSearchResults": m4,
    "notifications": MessageLookupByLibrary.simpleMessage("Notificaciones"),
    "pageNotFound": MessageLookupByLibrary.simpleMessage(
      "Página no encontrada",
    ),
    "pageNotFoundDesc": MessageLookupByLibrary.simpleMessage(
      "Lo sentimos, la página que buscas no existe o ha sido movida.",
    ),
    "password": MessageLookupByLibrary.simpleMessage("Contraseña"),
    "passwordHint": MessageLookupByLibrary.simpleMessage(
      "Introduce tu contraseña",
    ),
    "postsCount": m5,
    "postsCountFull": m6,
    "privacyContent1Desc": MessageLookupByLibrary.simpleMessage(
      "Recopilamos la mínima información personal necesaria para prestar nuestros servicios. Esto puede incluir tu dirección de correo electrónico, nombre de usuario y preferencias de uso. No vendemos ni compartimos tus datos personales con terceros.",
    ),
    "privacyContent1Title": MessageLookupByLibrary.simpleMessage(
      "Recopilación de información",
    ),
    "privacyContent2Desc": MessageLookupByLibrary.simpleMessage(
      "Tus datos se almacenan de forma segura en nuestros servidores con cifrado estándar del sector. Solo conservamos tus datos durante el tiempo necesario para prestar los servicios o según lo exija la ley.",
    ),
    "privacyContent2Title": MessageLookupByLibrary.simpleMessage(
      "Almacenamiento de datos",
    ),
    "privacyContent3Desc": MessageLookupByLibrary.simpleMessage(
      "Utilizamos cookies esenciales para garantizar el funcionamiento correcto de la plataforma. Se pueden utilizar cookies de análisis para mejorar la experiencia del usuario, que puedes desactivar en la configuración de tu navegador.",
    ),
    "privacyContent3Title": MessageLookupByLibrary.simpleMessage(
      "Cookies y seguimiento",
    ),
    "privacyContent4Desc": MessageLookupByLibrary.simpleMessage(
      "Tienes derecho a acceder, corregir o eliminar tus datos personales en cualquier momento. Contacta con nuestro equipo de soporte para cualquier solicitud relacionada con la privacidad.",
    ),
    "privacyContent4Title": MessageLookupByLibrary.simpleMessage(
      "Tus derechos",
    ),
    "privacyPolicy": MessageLookupByLibrary.simpleMessage(
      "Política de privacidad",
    ),
    "readPosts": MessageLookupByLibrary.simpleMessage("Artículos leídos"),
    "readingStats": MessageLookupByLibrary.simpleMessage(
      "Estadísticas de lecture",
    ),
    "readingTime": MessageLookupByLibrary.simpleMessage("Tiempo de lecture"),
    "recommend": MessageLookupByLibrary.simpleMessage("Recomendados"),
    "recommendedReading": MessageLookupByLibrary.simpleMessage(
      "Lecturas recomendadas",
    ),
    "relatedArticles": MessageLookupByLibrary.simpleMessage(
      "Artículos relacionados",
    ),
    "relatedPostsCount": m7,
    "relatedPostsCountFull": m8,
    "relatedTags": MessageLookupByLibrary.simpleMessage(
      "Etiquetas relacionadas",
    ),
    "reply": MessageLookupByLibrary.simpleMessage("Responder"),
    "search": MessageLookupByLibrary.simpleMessage("Buscar"),
    "searchHint": MessageLookupByLibrary.simpleMessage(
      "Buscar artículos, etiquetas...",
    ),
    "settings": MessageLookupByLibrary.simpleMessage("Configuración"),
    "share": MessageLookupByLibrary.simpleMessage("Compartir"),
    "termsContent1Desc": MessageLookupByLibrary.simpleMessage(
      "Al acceder y utilizar esta plataforma, aceptas quedar vinculado por estos Términos del servicio. Si no estás de acuerdo con alguna parte de estos términos, no debes utilizar la plataforma.",
    ),
    "termsContent1Title": MessageLookupByLibrary.simpleMessage(
      "Aceptación de los términos",
    ),
    "termsContent2Desc": MessageLookupByLibrary.simpleMessage(
      "Eres responsable de mantener la confidencialidad de tu cuenta. Aceptas no publicar contenido que sea ilegal, dañino, amenazante, abusivo o de cualquier otro modo objetable.",
    ),
    "termsContent2Title": MessageLookupByLibrary.simpleMessage(
      "Responsabilidades del usuario",
    ),
    "termsContent3Desc": MessageLookupByLibrary.simpleMessage(
      "Los usuarios no deben intentar acceder sin autorización a nuestros sistemas, interferir en el funcionamiento de la plataforma ni utilizar herramientas automatizadas para extraer o recopilar datos sin permiso.",
    ),
    "termsContent3Title": MessageLookupByLibrary.simpleMessage(
      "Actividades prohibidas",
    ),
    "termsContent4Desc": MessageLookupByLibrary.simpleMessage(
      "Nos reservamos el derecho de modificar estos términos en cualquier momento. El uso continuado de la plataforma tras los cambios constituye la aceptación de los términos actualizados.",
    ),
    "termsContent4Title": MessageLookupByLibrary.simpleMessage(
      "Modificaciones",
    ),
    "termsOfService": MessageLookupByLibrary.simpleMessage(
      "Términos del servicio",
    ),
    "themeColor": MessageLookupByLibrary.simpleMessage("Color del tema"),
    "themeLanguagePrefs": MessageLookupByLibrary.simpleMessage(
      "Tema, idioma y preferencias",
    ),
    "today": MessageLookupByLibrary.simpleMessage("Hoy"),
    "username": MessageLookupByLibrary.simpleMessage("Nombre de usuario"),
    "usernameHint": MessageLookupByLibrary.simpleMessage(
      "Introduce tu nombre de usuario",
    ),
    "versionInfo": MessageLookupByLibrary.simpleMessage(
      "Información de versión y ayuda",
    ),
    "viewReadingHistory": MessageLookupByLibrary.simpleMessage(
      "Ver historial de lecture",
    ),
    "views": MessageLookupByLibrary.simpleMessage("Vistas"),
    "weeksAgo": m9,
    "welcomeBack": MessageLookupByLibrary.simpleMessage(
      "¡Bienvenido de nuevo!",
    ),
    "writeComment": MessageLookupByLibrary.simpleMessage(
      "Escribe tu comentario...",
    ),
    "yearMonthDay": m10,
    "yesterday": MessageLookupByLibrary.simpleMessage("Ayer"),
  };
}
