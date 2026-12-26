---
title: 概要
---

- 適切な順序とは、空ではない各サブセットが最小要素 (@def:wo-well-order) を持つ厳密な線形順序です。有限線形順序、$\mathbb{N}$、その後に点が付いた $\mathbb{N}$、および井戸順序の辞書編集積 (@prop:wo-lex-product) は井戸順序です。 $\mathbb{Z}$ と $[0, 1]$ の有理数は (@ex:wo-not-well) ではありません。適切な順序には、無限の降順シーケンス (@prop:wo-basic-facts) はありません。
- @alg:wo-check は、一度に 1 ラウンドずつ最小の要素を取得することによって、有限関係が適切な順序であるかどうかを判断します。
- 次数同型は増加全単射 (@def:wo-isomorphism) です。適切な順序の $W$ の適切な初期セグメントは、点 (@def:wo-initial-segment、@prop:wo-segments-are-wa) より下のセグメント $W_a$ です。
- それ自体への整然とした増加マップには $f(x) \ge x$ (@lem:wo-increasing) があります。したがって、井戸順序はそのセグメントの 1 つのサブセットと同型ではなく (@prop:wo-no-segment-iso)、井戸順序間の同型は一意です (@prop:wo-iso-unique)。
- 2 つの整数のうち、1 つは他方または他方のセグメントと同型であり、1 つの場合のみが成立します (@thm:wo-comparison)。証明では、マッチングを $(a, b)$ と $A_a \cong B_b$ のペアのセットとして書き込みます。 @alg:wo-compare は、有限の注文に対してこれを実行します。
- 順序数は、$\in$ (@def:wo-ordinal) によって適切に順序付けされた推移的なセットです。順序数の各要素は順序数、つまりそれがマークするセグメント (@prop:wo-ordinal-elements) です。順序数は $\in$ によって線形に順序付けされます。これは適切な包含 (@prop:wo-ordinal-trichotomy) です。空ではない順順序数の各セットには最小要素があり、順順序数の各セットには最高値、つまりその和集合 (@prop:wo-sup) があります。
- 各井戸順序は、置換 (@thm:wo-ordinal-type、@def:wo-order-type) により、厳密に 1 つの順序、その順序タイプと同型になります。
- $\alpha$の後継は$\alpha \cup \{\alpha\}$(@def:wo-successor)です。各順序数は $0$、後継または制限 (@def:wo-limit、@prop:wo-three-kinds) です。最小制限は $\omega$ です。
- すべての順序数のセット (@thm:wo-burali-forti) は存在せず、順序数のクラスは、境界がある場合 (@prop:wo-bounded) に正確にセットになります。
- 各可算線形次数は $\mathbb{Q}$ (@thm:wo-countable-in-q) に埋め込まれます。順序数 $\omega^2$、$\omega^n$、および $\omega^\omega$ は、単純なルールを持つ有理数のセットです。可算順序数は、最小不可算順序数である $\omega_1$ 順序数を形成します。
- Mathlib では、`IsWellOrder` は整数、`Ordinal.type` と `Ordinal.typein` は順序タイプを示し、`ZFSet.IsOrdinal` はフォン ノイマンの定義、`not_small_ordinal` はブラリ-フォルティのパラドックスです。
