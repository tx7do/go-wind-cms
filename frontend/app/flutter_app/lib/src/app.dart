import 'package:flutter/material.dart';
import 'package:provider/provider.dart';

import 'package:flutter_easyloading/flutter_easyloading.dart';
import 'package:flutter_localizations/flutter_localizations.dart';

import 'package:flutter_app/generated/l10n.dart' as l10n;

import 'package:flutter_app/src/core/extensions/app_localizations_context.dart';
import 'package:flutter_app/src/core/themes/index.dart' as theme;
import 'package:flutter_app/src/core/utilities/logger.dart' show debug;

import 'app_router/app_router.dart' as pages;

/// 应用程序
class CMSApp extends StatefulWidget {
  const CMSApp({super.key});

  @override
  State<CMSApp> createState() => _CMSAppState();
}

class _CMSAppState extends State<CMSApp> {
  @override
  void initState() {
    super.initState();
  }

  @override
  Widget build(BuildContext context) {
    // ScreenUtil 已移除：观感全部走 token + WidthClass，不再按 designSize 缩放
    return _buildMaterialApp(context);
  }

  Widget _buildMaterialApp(BuildContext context) {
    final delegate = l10n.S.delegate;
    final cubit = context.read<theme.AppThemeCubit>();
    cubit.init();

    return MaterialApp.router(
      debugShowCheckedModeBanner: false,
      onGenerateTitle: (context) => context.loc.appName,
      routerConfig: pages.AppRouter.router,
      theme: theme.getLightTheme(),
      darkTheme: theme.getDarkTheme(),
      // 3.47 起滚动观感归 MaterialApp（ThemeData 不再收 scrollBehavior）
      scrollBehavior: const theme.AppScrollBehavior(),
      themeMode: context.watch<theme.AppThemeCubit>().themeMode,
      locale: context.watch<theme.AppThemeCubit>().currentLocale,
      builder: (context, routerChild) {
        // EasyLoading 作为路由的外部包装
        final easyLoadingBuilder = EasyLoading.init();
        return easyLoadingBuilder(context, routerChild);
      },
      localizationsDelegates: [
        GlobalMaterialLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
        delegate,
      ],
      supportedLocales: l10n.S.delegate.supportedLocales,
      localeListResolutionCallback: (locales, supportedLocales) {
        debug('locale list: $locales');
        if (locales == null || locales.isEmpty) {
          return supportedLocales.first;
        }
        for (final locale in locales) {
          final match = _matchSupportedLocale(locale, supportedLocales);
          if (match != null) return match;
        }
        return supportedLocales.first;
      },
    );
  }

  /// 把系统上报的 locale 归并到受支持的语言：
  /// 1. 精确匹配（zh-CN → zh_CN）；
  /// 2. 中文按文字体系/地区分流——繁体（Hant / TW / HK / MO）→ zh-TW，其余 → zh-CN，
  ///    否则 zh-Hant-TW 这类标签会按语言码落到列表首项 zh-CN（简体）；
  /// 3. 语言代码匹配（忽略国家代码差异，如 ja-JP → ja_JP、es-MX → es_ES）。
  static Locale? _matchSupportedLocale(Locale locale, Iterable<Locale> supported) {
    final list = supported.toList();
    for (final sl in list) {
      if (sl == locale) return sl;
    }
    if (locale.languageCode == 'zh') {
      final traditional =
          locale.scriptCode == 'Hant' ||
          const {'TW', 'HK', 'MO'}.contains(locale.countryCode);
      final target = traditional
          ? const Locale('zh', 'TW')
          : const Locale('zh', 'CN');
      for (final sl in list) {
        if (sl == target) return sl;
      }
    }
    for (final sl in list) {
      if (sl.languageCode == locale.languageCode) return sl;
    }
    return null;
  }
}
