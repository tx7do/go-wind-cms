import 'package:flutter/material.dart';

import 'package:flutter_app/generated/l10n.dart';
import 'package:flutter_app/generated/api/app/service/v1/index.dart'
    show ContentServiceV1Post, ContentServiceV1Tag, InteractionServiceV1TargetType,
        InteractionServiceV1CounterMetric;
import 'package:flutter_app/src/features/cms/services/post_service.dart';
import 'package:flutter_app/src/features/cms/services/tag_service.dart';
import 'package:flutter_app/src/features/cms/services/interaction_service.dart';
import 'package:flutter_app/src/features/cms/widgets/post_card.dart';
import 'package:flutter_app/src/core/layout/adaptive_content.dart';
import 'package:flutter_app/src/core/themes/tokens.dart';
import 'package:flutter_app/src/core/widgets/app_back_button.dart';
import 'package:flutter_app/src/features/cms/pages/home/widgets/section_header.dart';
import 'package:flutter_app/src/features/cms/pages/home/widgets/web_post_grid.dart';
import 'package:flutter_app/src/core/widgets/responsive_layout.dart';
import 'package:flutter_app/src/core/utils/translation_helpers.dart';

typedef Post = ContentServiceV1Post;

/// 标签文章列表页
class TagFeedPage extends StatefulWidget {
  final int tagId;

  const TagFeedPage({super.key, required this.tagId});

  @override
  State<TagFeedPage> createState() => _TagFeedPageState();
}

class _TagFeedPageState extends State<TagFeedPage> {
  final _postService = PostService();
  final _tagService = TagService();

  List<Post> _posts = [];
  List<ContentServiceV1Tag> _tags = [];
  bool _isLoading = true;

  // 点赞计数缓存：key 为 post.id。计数来自 interaction_counter 表
  // （post.likes 列已移除），由 InteractionService.GetCounts 批量查询。
  Map<Object, int> _likeCounts = {};

  final _interactionService = InteractionService();

  @override
  void initState() {
    super.initState();
    _loadData();
  }

  Future<void> _loadData() async {
    final results = await Future.wait([
      _postService.list(),
      _tagService.list(),
    ]);

    if (!mounted) return;

    final posts = (results[0] as ListPostResponse?)?.items ?? [];
    final ids = posts
        .where((p) => p.id != null)
        .map((p) => p.id!)
        .toList(growable: false);
    Map<Object, int> likeCounts = {};
    if (ids.isNotEmpty) {
      final countsResp = await _interactionService.getCounts(
          InteractionServiceV1TargetType.targetTypePost,
          ids,
          [InteractionServiceV1CounterMetric.counterMetricLike]);
      likeCounts = InteractionService.extractCountMap(
          countsResp,
          ids,
          InteractionServiceV1CounterMetric.counterMetricLike);
    }
    if (!mounted) return;

    setState(() {
      _posts = posts;
      _likeCounts = likeCounts;
      _tags = (results[1] as ListTagResponse?)?.items ?? [];
      _isLoading = false;
    });
  }

  @override
  Widget build(BuildContext context) {
    if (_isLoading) {
      return const Center(child: CircularProgressIndicator());
    }

    return ResponsiveLayout(
      mobileBody: _buildView(context, isMobile: true),
      webBody: _buildView(context, isMobile: false),
    );
  }

  Widget _buildView(BuildContext context, {required bool isMobile}) {
    final theme = Theme.of(context);
    final tag = _tags.firstWhere(
      (t) => t.id != null && t.id == widget.tagId,
      orElse: () => ContentServiceV1Tag(),
    );
    final tagName = getTagName(tag);
    final posts = _posts
        .where((p) => (p.tagIds ?? []).contains(tag.id))
        .toList();

    final appBar = AppBar(
      backgroundColor: theme.colorScheme.surface,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      leading: const AppBackButton(),
      title: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(Icons.tag, size: isMobile ? 18 : 18, color: theme.colorScheme.primary),
          SizedBox(width: isMobile ? 4 : 4),
          Text(tagName, style: TextStyle(fontSize: isMobile ? 18 : 18, fontWeight: FontWeight.bold)),
        ],
      ),
      centerTitle: true,
      bottom: PreferredSize(
        preferredSize: Size.fromHeight(isMobile ? 32 : 32),
        child: Padding(
          padding: EdgeInsets.only(bottom: isMobile ? 12 : 12),
          child: Text(
            S.of(context).relatedPostsCountFull(tag.postCount ?? 0),
            style: TextStyle(fontSize: isMobile ? 13 : 13, color: theme.colorScheme.onSurface.withAlpha(120)),
          ),
        ),
      ),
    );

    final body = posts.isEmpty
        ? Center(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(Icons.article_outlined, size: 56, color: theme.colorScheme.onSurface.withAlpha(60)),
                const SizedBox(height: 14),
                Text(S.of(context).noRelatedPosts, style: TextStyle(fontSize: 15, color: theme.colorScheme.onSurface.withAlpha(120))),
              ],
            ),
          )
        : _buildBody(context, posts, isMobile);

    // 宽屏由壳层 AdaptiveShell 提供 Scaffold
    if (!isMobile) return body;

    return Scaffold(
      backgroundColor: theme.scaffoldBackgroundColor,
      appBar: appBar,
      body: body,
    );
  }

  Widget _buildBody(BuildContext context, List<Post> posts, bool isMobile) {
    if (!isMobile) {
      // Web 端：版心 + 页头（标签名此前只在移动端 AppBar 上）+ 自适应网格，
      // 不再单列全宽渲染卡片（一张卡撑满 1250px 的观感）
      final space = Theme.of(context).space;
      final tagName = getTagName(_tags.firstWhere(
        (t) => t.id != null && t.id == widget.tagId,
        orElse: () => ContentServiceV1Tag(),
      ));
      return CustomScrollView(
        slivers: [
          SliverPadding(
            padding: const EdgeInsets.symmetric(horizontal: 24),
            sliver: SliverToBoxAdapter(
              child: AdaptiveContent(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    SizedBox(height: space.lg),
                    SectionHeader(
                      title: tagName.isEmpty ? '#' : '# $tagName',
                      count: posts.length,
                    ),
                    SizedBox(height: space.lg),
                    WebPostGrid(
                      posts: posts,
                      categories: const [],
                      tags: const [],
                      likeCounts: _likeCounts,
                    ),
                    SizedBox(height: space.block - space.lg),
                  ],
                ),
              ),
            ),
          ),
        ],
      );
    }

    return ListView.builder(
      padding: EdgeInsets.symmetric(horizontal: 16, vertical: 8),
      itemCount: posts.length,
      itemBuilder: (context, index) => Padding(
        padding: EdgeInsets.only(bottom: 12),
        child: PostCard(
            post: posts[index],
            likeCount: _likeCounts[posts[index].id] ?? 0),
      ),
    );
  }
}
