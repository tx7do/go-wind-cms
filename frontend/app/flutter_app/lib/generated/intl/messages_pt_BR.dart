// DO NOT EDIT. This is code generated via package:intl/generate_localized.dart
// This is a library that provides messages for a pt_BR locale. All the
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
  String get localeName => 'pt_BR';

  static String m0(count) => "${count} posts";

  static String m1(count) => "${count} artigos";

  static String m2(count) => "${count} artigos favoritados";

  static String m3(query) => "Nenhum resultado encontrado para \"${query}\"";

  static String m4(count) => "Artigos relacionados (${count})";

  static String m5(count) => "Comentários (${count})";

  static String m6(days) => "Há ${days} dias";

  static String m7(weeks) => "Há ${weeks} semanas";

  static String m8(month, day) => "${day}/${month}";

  static String m9(year, month, day) => "${day}/${month}/${year}";

  static String m10(count) => "${count} artigos relacionados";

  final messages = _notInlinedMessages(_notInlinedMessages);
  static Map<String, Function> _notInlinedMessages(_) => <String, Function>{
    "about": MessageLookupByLibrary.simpleMessage("Sobre"),
    "aboutFeature1Desc": MessageLookupByLibrary.simpleMessage("Crie, edite e publique conteúdo com um editor intuitivo e poderoso"),
    "aboutFeature1Title": MessageLookupByLibrary.simpleMessage("Gestão de conteúdo"),
    "aboutFeature2Desc": MessageLookupByLibrary.simpleMessage("Internacionalização integrada para atender facilmente a um público global"),
    "aboutFeature2Title": MessageLookupByLibrary.simpleMessage("Suporte multilíngue"),
    "aboutFeature3Desc": MessageLookupByLibrary.simpleMessage("Experiência fluida em Web, iOS, Android e desktop"),
    "aboutFeature3Title": MessageLookupByLibrary.simpleMessage("Multiplataforma"),
    "aboutSubtitle": MessageLookupByLibrary.simpleMessage("Um sistema moderno de gerenciamento de conteúdo desenvolvido com Go e Flutter"),
    "aboutTechStack": MessageLookupByLibrary.simpleMessage("Desenvolvido com"),
    "allLoaded": MessageLookupByLibrary.simpleMessage("— Tudo carregado —"),
    "allPosts": MessageLookupByLibrary.simpleMessage("Todos os posts"),
    "appName": MessageLookupByLibrary.simpleMessage("GoWind CMS"),
    "appearance": MessageLookupByLibrary.simpleMessage("Aparência"),
    "backToHome": MessageLookupByLibrary.simpleMessage("Voltar ao início"),
    "bookmarkHint": MessageLookupByLibrary.simpleMessage("Toque no botão de favoritar durante a leitura para salvar"),
    "bookmarkedCount": m2,
    "bookmarkedPostsLabel": MessageLookupByLibrary.simpleMessage("Favoritado"),
    "bookmarks": MessageLookupByLibrary.simpleMessage("Favoritos"),
    "browseCategories": MessageLookupByLibrary.simpleMessage("Explorar categorias"),
    "browseHistory": MessageLookupByLibrary.simpleMessage("Histórico de leitura"),
    "cancel": MessageLookupByLibrary.simpleMessage("Cancelar"),
    "comments": MessageLookupByLibrary.simpleMessage("Comentários"),
    "commentsCount": m5,
    "confirm": MessageLookupByLibrary.simpleMessage("Confirmar"),
    "contactCommunity": MessageLookupByLibrary.simpleMessage("Comunidade"),
    "contactCommunityDesc": MessageLookupByLibrary.simpleMessage("Participe da nossa comunidade de desenvolvedores no GitHub para relatar problemas, compartilhar ideias e contribuir com o projeto."),
    "contactEmail": MessageLookupByLibrary.simpleMessage("E-mail / Telefone"),
    "contactEmailDesc": MessageLookupByLibrary.simpleMessage("Você pode entrar em contato pelo e-mail support@gowind.dev para dúvidas, sugestões ou feedback. Normalmente respondemos em 1 a 2 dias úteis."),
    "contactUs": MessageLookupByLibrary.simpleMessage("Fale conosco"),
    "contactWebsite": MessageLookupByLibrary.simpleMessage("Site"),
    "contactWebsiteDesc": MessageLookupByLibrary.simpleMessage("Visite nosso site oficial gowind.dev para conferir as últimas atualizações, documentação e recursos da comunidade."),
    "dark": MessageLookupByLibrary.simpleMessage("Escuro"),
    "darkMode": MessageLookupByLibrary.simpleMessage("Modo escuro"),
    "daysAgo": m6,
    "disclaimer": MessageLookupByLibrary.simpleMessage("Aviso legal"),
    "disclaimerContent1Desc": MessageLookupByLibrary.simpleMessage("As informações fornecidas nesta plataforma destinam-se apenas a fins informativos gerais. Não garantimos a integridade, precisão ou confiabilidade do conteúdo. Qualquer ação tomada com base nessas informações é de sua inteira responsabilidade."),
    "disclaimerContent1Title": MessageLookupByLibrary.simpleMessage("Precisão do conteúdo"),
    "disclaimerContent2Desc": MessageLookupByLibrary.simpleMessage("Esta plataforma pode conter links para sites externos. Não temos controle sobre o conteúdo e a natureza desses sites e não nos responsabilizamos por danos decorrentes de sua navegação ou uso."),
    "disclaimerContent2Title": MessageLookupByLibrary.simpleMessage("Links externos"),
    "disclaimerContent3Desc": MessageLookupByLibrary.simpleMessage("Em nenhuma hipótese seremos responsáveis por quaisquer danos diretos, indiretos, incidentais, consequenciais ou especiais decorrentes ou relacionados ao uso desta plataforma."),
    "disclaimerContent3Title": MessageLookupByLibrary.simpleMessage("Limitação de responsabilidade"),
    "discover": MessageLookupByLibrary.simpleMessage("Descobrir"),
    "errorAccessTokenNotFound": MessageLookupByLibrary.simpleMessage("Token de acesso não encontrado"),
    "errorBadGateway": MessageLookupByLibrary.simpleMessage("Gateway inválido"),
    "errorBadRequest": MessageLookupByLibrary.simpleMessage("Solicitação inválida"),
    "errorConflict": MessageLookupByLibrary.simpleMessage("Conflito de dados. Atualize e tente novamente"),
    "errorDefault": MessageLookupByLibrary.simpleMessage("Falha na operação. Tente novamente mais tarde."),
    "errorDeleteFailed": MessageLookupByLibrary.simpleMessage("Falha ao excluir"),
    "errorDepartmentNotFound": MessageLookupByLibrary.simpleMessage("Departamento não encontrado"),
    "errorDownloadFailed": MessageLookupByLibrary.simpleMessage("Falha ao baixar"),
    "errorExpectationFailed": MessageLookupByLibrary.simpleMessage("Falha na expectativa"),
    "errorFailedDependency": MessageLookupByLibrary.simpleMessage("Falha na operação dependente"),
    "errorFileNotFound": MessageLookupByLibrary.simpleMessage("Arquivo não encontrado"),
    "errorFileTooLarge": MessageLookupByLibrary.simpleMessage("O arquivo é muito grande"),
    "errorForbidden": MessageLookupByLibrary.simpleMessage("Você não tem permissão para executar esta ação"),
    "errorGatewayTimeout": MessageLookupByLibrary.simpleMessage("Tempo limite do gateway esgotado"),
    "errorGone": MessageLookupByLibrary.simpleMessage("O recurso não está mais disponível"),
    "errorHttpVersionNotSupported": MessageLookupByLibrary.simpleMessage("Versão HTTP não suportada"),
    "errorImATeapot": MessageLookupByLibrary.simpleMessage("O servidor recusou processar a solicitação"),
    "errorIncorrectAccessToken": MessageLookupByLibrary.simpleMessage("Token de acesso incorreto"),
    "errorIncorrectAppSecret": MessageLookupByLibrary.simpleMessage("Segredo do aplicativo incorreto"),
    "errorIncorrectRefreshToken": MessageLookupByLibrary.simpleMessage("Token de atualização incorreto"),
    "errorInsufficientStorage": MessageLookupByLibrary.simpleMessage("Espaço de armazenamento insuficiente"),
    "errorInternalServerError": MessageLookupByLibrary.simpleMessage("Erro interno do servidor"),
    "errorInvalidGrantType": MessageLookupByLibrary.simpleMessage("Tipo de autorização não suportado"),
    "errorInvalidPassword": MessageLookupByLibrary.simpleMessage("Usuário ou senha incorretos"),
    "errorInvalidToken": MessageLookupByLibrary.simpleMessage("Token inválido"),
    "errorInvalidUserid": MessageLookupByLibrary.simpleMessage("ID de usuário inválido"),
    "errorLengthRequired": MessageLookupByLibrary.simpleMessage("Cabeçalho Content-Length obrigatório"),
    "errorLocked": MessageLookupByLibrary.simpleMessage("O recurso está bloqueado"),
    "errorLoopDetected": MessageLookupByLibrary.simpleMessage("Loop de solicitação detectado"),
    "errorMethodNotAllowed": MessageLookupByLibrary.simpleMessage("Método HTTP não permitido"),
    "errorMisdirectedRequest": MessageLookupByLibrary.simpleMessage("Solicitação roteada incorretamente"),
    "errorNetworkAuthenticationRequired": MessageLookupByLibrary.simpleMessage("Autenticação de rede obrigatória"),
    "errorNetworkConnectTimeoutError": MessageLookupByLibrary.simpleMessage("Tempo limite de conexão de rede esgotado"),
    "errorNetworkError": MessageLookupByLibrary.simpleMessage("Erro de rede. Verifique sua conexão."),
    "errorNetworkReadTimeoutError": MessageLookupByLibrary.simpleMessage("Tempo limite de leitura de rede esgotado"),
    "errorNotAcceptable": MessageLookupByLibrary.simpleMessage("Solicitação não aceitável"),
    "errorNotExtended": MessageLookupByLibrary.simpleMessage("Extensões adicionais obrigatórias"),
    "errorNotFound": MessageLookupByLibrary.simpleMessage("O recurso solicitado não existe"),
    "errorNotImplemented": MessageLookupByLibrary.simpleMessage("Ainda não implementado"),
    "errorOccurred": MessageLookupByLibrary.simpleMessage("Ocorreu um erro!"),
    "errorOrganizationNotFound": MessageLookupByLibrary.simpleMessage("Organização não encontrada"),
    "errorPayloadTooLarge": MessageLookupByLibrary.simpleMessage("Payload da solicitação muito grande"),
    "errorPaymentRequired": MessageLookupByLibrary.simpleMessage("Pagamento obrigatório"),
    "errorPositionNotFound": MessageLookupByLibrary.simpleMessage("Cargo não encontrado"),
    "errorPreconditionFailed": MessageLookupByLibrary.simpleMessage("Falha de pré-condição"),
    "errorPreconditionRequired": MessageLookupByLibrary.simpleMessage("Pré-condição obrigatória"),
    "errorProxyAuthenticationRequired": MessageLookupByLibrary.simpleMessage("Autenticação de proxy obrigatória"),
    "errorRangeNotSatisfiable": MessageLookupByLibrary.simpleMessage("Intervalo solicitado não satisfatório"),
    "errorRefreshTokenNotFound": MessageLookupByLibrary.simpleMessage("Token de atualização não encontrado"),
    "errorRequestHeaderFieldsTooLarge": MessageLookupByLibrary.simpleMessage("Cabeçalhos da solicitação muito grandes"),
    "errorRequestTimeout": MessageLookupByLibrary.simpleMessage("Tempo limite da solicitação esgotado"),
    "errorRoleNotFound": MessageLookupByLibrary.simpleMessage("Perfil não encontrado"),
    "errorServiceUnavailable": MessageLookupByLibrary.simpleMessage("Serviço temporariamente indisponível"),
    "errorTenantNotFound": MessageLookupByLibrary.simpleMessage("Locatário não encontrado"),
    "errorTimeout": MessageLookupByLibrary.simpleMessage("Tempo limite da requisição esgotado. Tente novamente mais tarde."),
    "errorTokenExpired": MessageLookupByLibrary.simpleMessage("Sessão expirada. Faça login novamente"),
    "errorTokenNotExist": MessageLookupByLibrary.simpleMessage("Token não encontrado"),
    "errorTooEarly": MessageLookupByLibrary.simpleMessage("Solicitação enviada cedo demais"),
    "errorTooManyRequests": MessageLookupByLibrary.simpleMessage("Muitas solicitações. Aguarde um momento"),
    "errorUnauthorized": MessageLookupByLibrary.simpleMessage("Não autenticado ou sessão expirada"),
    "errorUnavailableForLegalReasons": MessageLookupByLibrary.simpleMessage("Indisponível por motivos legais"),
    "errorUnprocessableEntity": MessageLookupByLibrary.simpleMessage("Não foi possível processar os dados da solicitação"),
    "errorUnsupportedMediaType": MessageLookupByLibrary.simpleMessage("Tipo de mídia não suportado"),
    "errorUpgradeRequired": MessageLookupByLibrary.simpleMessage("Atualização obrigatória"),
    "errorUploadFailed": MessageLookupByLibrary.simpleMessage("Falha ao enviar"),
    "errorUriTooLong": MessageLookupByLibrary.simpleMessage("URI da solicitação muito longa"),
    "errorUserFreeze": MessageLookupByLibrary.simpleMessage("Esta conta foi suspensa"),
    "errorUserNotFound": MessageLookupByLibrary.simpleMessage("Usuário não encontrado"),
    "errorVariantAlsoNegotiates": MessageLookupByLibrary.simpleMessage("Erro de negociação de variante"),
    "featureNotAvailable": MessageLookupByLibrary.simpleMessage("Este recurso estará disponível em breve"),
    "followSystem": MessageLookupByLibrary.simpleMessage("Administração do sistema"),
    "footerText": MessageLookupByLibrary.simpleMessage("© 2026 GoWind CMS  ·  Desenvolvido com Flutter"),
    "guestUser": MessageLookupByLibrary.simpleMessage("Convidado"),
    "home": MessageLookupByLibrary.simpleMessage("Início"),
    "hotSearch": MessageLookupByLibrary.simpleMessage("Buscas populares"),
    "hotTags": MessageLookupByLibrary.simpleMessage("Tags populares"),
    "language": MessageLookupByLibrary.simpleMessage("Linguagem do script"),
    "latestPosts": MessageLookupByLibrary.simpleMessage("Posts mais recentes"),
    "light": MessageLookupByLibrary.simpleMessage("Claro"),
    "likes": MessageLookupByLibrary.simpleMessage("Curtidas"),
    "login": MessageLookupByLibrary.simpleMessage("Entrar"),
    "loginButton": MessageLookupByLibrary.simpleMessage("Entrar"),
    "loginFailed": MessageLookupByLibrary.simpleMessage("Falha no login, verifique usuário e senha"),
    "loginForMore": MessageLookupByLibrary.simpleMessage("Faça login para acessar mais recursos"),
    "loginSuccess": MessageLookupByLibrary.simpleMessage("Login realizado com sucesso"),
    "logout": MessageLookupByLibrary.simpleMessage("Sair"),
    "logoutConfirm": MessageLookupByLibrary.simpleMessage("Tem certeza de que deseja sair?"),
    "manageComments": MessageLookupByLibrary.simpleMessage("Gerencie seus comentários"),
    "me": MessageLookupByLibrary.simpleMessage("Eu"),
    "monthDay": m8,
    "myBookmarks": MessageLookupByLibrary.simpleMessage("Meus favoritos"),
    "myComments": MessageLookupByLibrary.simpleMessage("Meus comentários"),
    "noBookmarks": MessageLookupByLibrary.simpleMessage("Nenhum artigo favoritado ainda"),
    "noCommentsYet": MessageLookupByLibrary.simpleMessage("Nenhum comentário ainda"),
    "noNewMessages": MessageLookupByLibrary.simpleMessage("Nenhuma nova mensagem"),
    "noRelatedPosts": MessageLookupByLibrary.simpleMessage("Nenhum artigo relacionado ainda"),
    "noSearchResults": m3,
    "notifications": MessageLookupByLibrary.simpleMessage("Gestão de notificações"),
    "pageNotFound": MessageLookupByLibrary.simpleMessage("Página não encontrada"),
    "pageNotFoundDesc": MessageLookupByLibrary.simpleMessage("Desculpe, a página que você procura não existe ou foi movida."),
    "password": MessageLookupByLibrary.simpleMessage("Senha"),
    "passwordHint": MessageLookupByLibrary.simpleMessage("Digite a senha"),
    "postsCount": m0,
    "postsCountFull": m1,
    "privacyContent1Desc": MessageLookupByLibrary.simpleMessage("Coletamos o mínimo de informações pessoais necessárias para prestar nossos serviços. Isso pode incluir seu endereço de e-mail, nome de usuário e preferências de uso. Não vendemos nem compartilhamos seus dados pessoais com terceiros."),
    "privacyContent1Title": MessageLookupByLibrary.simpleMessage("Coleta de informações"),
    "privacyContent2Desc": MessageLookupByLibrary.simpleMessage("Seus dados são armazenados com segurança em nossos servidores usando criptografia padrão de mercado. Mantemos seus dados apenas pelo tempo necessário para fornecer os serviços ou conforme exigido por lei."),
    "privacyContent2Title": MessageLookupByLibrary.simpleMessage("Armazenamento de dados"),
    "privacyContent3Desc": MessageLookupByLibrary.simpleMessage("Usamos cookies essenciais para garantir o funcionamento adequado da plataforma. Cookies de análise podem ser usados para melhorar a experiência do usuário e podem ser desativados nas configurações do navegador."),
    "privacyContent3Title": MessageLookupByLibrary.simpleMessage("Cookies e rastreamento"),
    "privacyContent4Desc": MessageLookupByLibrary.simpleMessage("Você tem o direito de acessar, corrigir ou excluir seus dados pessoais a qualquer momento. Entre em contato com nossa equipe de suporte para solicitações relacionadas à privacidade."),
    "privacyContent4Title": MessageLookupByLibrary.simpleMessage("Seus direitos"),
    "privacyPolicy": MessageLookupByLibrary.simpleMessage("Política de Privacidade"),
    "readPosts": MessageLookupByLibrary.simpleMessage("Artigos lidos"),
    "readingStats": MessageLookupByLibrary.simpleMessage("Estatísticas de leitura"),
    "readingTime": MessageLookupByLibrary.simpleMessage("Tempo de leitura"),
    "recommend": MessageLookupByLibrary.simpleMessage("Recomendar"),
    "recommendedReading": MessageLookupByLibrary.simpleMessage("Leitura recomendada"),
    "relatedArticles": MessageLookupByLibrary.simpleMessage("Artigos relacionados"),
    "relatedPostsCount": m4,
    "relatedPostsCountFull": m10,
    "relatedTags": MessageLookupByLibrary.simpleMessage("Tags relacionadas"),
    "reply": MessageLookupByLibrary.simpleMessage("Responder"),
    "search": MessageLookupByLibrary.simpleMessage("Pesquisar"),
    "searchHint": MessageLookupByLibrary.simpleMessage("Pesquisar artigos, tags..."),
    "settings": MessageLookupByLibrary.simpleMessage("Configurações"),
    "share": MessageLookupByLibrary.simpleMessage("Compartilhar"),
    "termsContent1Desc": MessageLookupByLibrary.simpleMessage("Ao acessar e usar esta plataforma, você concorda em cumprir estes Termos de Serviço. Caso não concorde com qualquer parte destes termos, não utilize a plataforma."),
    "termsContent1Title": MessageLookupByLibrary.simpleMessage("Aceitação dos termos"),
    "termsContent2Desc": MessageLookupByLibrary.simpleMessage("Você é responsável por manter a confidencialidade da sua conta. Você concorda em não publicar nenhum conteúdo ilegal, prejudicial, ameaçador, abusivo ou de outra forma censurável."),
    "termsContent2Title": MessageLookupByLibrary.simpleMessage("Responsabilidades do usuário"),
    "termsContent3Desc": MessageLookupByLibrary.simpleMessage("Os usuários não devem tentar obter acesso não autorizado aos nossos sistemas, interferir na operação da plataforma ou usar ferramentas automatizadas para extrair ou coletar dados sem permissão."),
    "termsContent3Title": MessageLookupByLibrary.simpleMessage("Atividades proibidas"),
    "termsContent4Desc": MessageLookupByLibrary.simpleMessage("Reservamo-nos o direito de modificar estes termos a qualquer momento. O uso contínuo da plataforma após as alterações implica a aceitação dos termos atualizados."),
    "termsContent4Title": MessageLookupByLibrary.simpleMessage("Modificações"),
    "termsOfService": MessageLookupByLibrary.simpleMessage("Termos de Serviço"),
    "themeColor": MessageLookupByLibrary.simpleMessage("Cor do tema"),
    "themeLanguagePrefs": MessageLookupByLibrary.simpleMessage("Tema, idioma e preferências"),
    "today": MessageLookupByLibrary.simpleMessage("Hoje"),
    "username": MessageLookupByLibrary.simpleMessage("Nome de usuário"),
    "usernameHint": MessageLookupByLibrary.simpleMessage("Digite o nome de usuário"),
    "versionInfo": MessageLookupByLibrary.simpleMessage("Informações da versão e ajuda"),
    "viewReadingHistory": MessageLookupByLibrary.simpleMessage("Ver histórico de leitura"),
    "views": MessageLookupByLibrary.simpleMessage("Visualizações"),
    "weeksAgo": m7,
    "welcomeBack": MessageLookupByLibrary.simpleMessage("Bem-vindo de volta"),
    "writeComment": MessageLookupByLibrary.simpleMessage("Escreva seu comentário..."),
    "yearMonthDay": m9,
    "yesterday": MessageLookupByLibrary.simpleMessage("Ontem"),
  };
}
