import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter/material.dart';

import 'package:flutter_app/generated/l10n.dart';
import 'package:flutter_app/src/core/themes/tokens.dart';
import 'package:flutter_app/generated/api/app/service/v1/index.dart'
    show ContentServiceV1Post, ContentServiceV1Category;
import 'package:flutter_app/src/core/utils/translation_helpers.dart';

typedef Post = ContentServiceV1Post;
typedef Category = ContentServiceV1Category;

class PostHeader extends StatelessWidget {
  final Post post;
  final bool isMobile;
  final List<Category> categories;

  const PostHeader({
    super.key,
    required this.post,
    required this.isMobile,
    required this.categories,
  });

  String get _title => getPostTitle(post);

  String? get _cover => getPostThumbnail(post);

  String get _categoryName {
    if ((post.categoryIds ?? []).isEmpty) return '';
    final catId = post.categoryIds!.first;
    try {
      final cat = categories.firstWhere((c) => c.id != null && c.id == catId);
      return getCategoryName(cat);
    } catch (_) {
      return '';
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Padding(
      padding: EdgeInsets.fromLTRB(
        isMobile ? 20 : 0,
        8,
        isMobile ? 20 : 0,
        0,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (_cover != null && _cover!.isNotEmpty) ...[
            ClipRRect(
              borderRadius: BorderRadius.circular(12),
              child: ConstrainedBox(
                constraints: BoxConstraints(
                  maxHeight: isMobile ? 200 : 280,
                ),
                child: SizedBox(
                  width: double.infinity,
                  child: CachedNetworkImage(
                    imageUrl: _cover!,
                    fit: BoxFit.cover,
                    placeholder: (_, __) => Container(
                      height: isMobile ? 180 : 240,
                      color: theme.palette.surfaceLow,
                    ),
                    errorWidget: (_, __, ___) => const SizedBox.shrink(),
                  ),
                ),
              ),
            ),
            const SizedBox(height: 16),
          ],
          Text(
            _title,
            style: TextStyle(
              fontSize: isMobile ? 22 : 24,
              fontWeight: FontWeight.bold,
              color: theme.colorScheme.onSurface,
              height: 1.4,
            ),
          ),
          SizedBox(height: isMobile ? 14 : 14),
          Row(
            children: [
              CircleAvatar(
                radius: isMobile ? 18 : 18,
                backgroundColor: theme.colorScheme.primaryContainer,
                child: Text(
                  post.authorName?.isNotEmpty == true
                      ? post.authorName![0]
                      : '?',
                  style: TextStyle(
                    fontSize: isMobile ? 14 : 14,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              SizedBox(width: isMobile ? 10 : 10),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      post.authorName ?? '',
                      style: TextStyle(
                        fontSize: isMobile ? 14 : 14,
                        fontWeight: FontWeight.w500,
                        color: theme.colorScheme.onSurface,
                      ),
                    ),
                    SizedBox(height: isMobile ? 2 : 2),
                    Text(
                      post.publishTime != null
                          ? _formatDate(context, DateTime.parse(post.publishTime!))
                          : '',
                      style: TextStyle(
                        fontSize: isMobile ? 12 : 12,
                        color: theme.colorScheme.onSurface.withAlpha(120),
                      ),
                    ),
                  ],
                ),
              ),
              if (_categoryName.isNotEmpty)
                Container(
                  padding: EdgeInsets.symmetric(
                    horizontal: isMobile ? 12 : 12,
                    vertical: isMobile ? 5 : 5,
                  ),
                  decoration: BoxDecoration(
                    color: theme.colorScheme.primaryContainer.withAlpha(
                      (0.5 * 255).round(),
                    ),
                    borderRadius: BorderRadius.circular(isMobile ? 12 : 12),
                  ),
                  child: Text(
                    _categoryName,
                    style: TextStyle(fontSize: isMobile ? 12 : 12),
                  ),
                ),
            ],
          ),
          Divider(
            height: isMobile ? 24 : 24,
            thickness: 1,
            color: theme.palette.hairline,
          ),
        ],
      ),
    );
  }

  String _formatDate(BuildContext context, DateTime date) {
    final loc = S.of(context);
    return loc.yearMonthDay(date.year, date.month, date.day);
  }
}
