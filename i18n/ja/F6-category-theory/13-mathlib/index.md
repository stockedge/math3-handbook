---
title: Mathlib の圏論
---

証明アシスタント Lean の数学ライブラリである Mathlib には、圏論の大規模なライブラリがあります。圏、関手、自然変換、極限、付加、モナド、アーベル圏、モノイダル圏、Kan 拡張および層を定義します。この本の各章にはその定義があり、@fig:ctml-map はその定義を示しています。定義は本書の内容と実質的に一致していますが、形式は異なります。 Lean は矢印の順序でコンポジットを書き込み、ユニバース レベルを追跡し、グループとその操作をカテゴリの 1 つのオブジェクトにパックします。

::: figure fig:ctml-map {fig=f6-ctml-map width=0.95}
この本の各章は、主な定義を保持する Mathlib のファイルおよびフォルダーと対比されています。パスは、空間上の層が Mathlib/Topology/Sheaves にある第 12 章を除き、Mathlib/Category Theory フォルダーに対する相対パスです。スラッシュで終わるパスはフォルダーです。第 5 章と第 8 章から第 12 章はそれぞれ 1 つまたは 2 つのフォルダーに収まり、他の各章は 1 つまたは 2 つのファイルに収まります。
:::

この章ではこのライブラリについて説明します。 Mathlib が第 1 章から第 12 章の定義をどのように記述し、自動化によって公理をどのように証明するかを示します。ライブラリ内で名前を検索する方法も示します。最後のセクションでは、有限ポセットのカテゴリ、ファ​​ンクターとしてのモノトーン マップ、付属物としてのガロア接続という小さなプロジェクトを構築します。

この章のすべての Mathlib 名は、この本で固定されている Mathlib のバージョン (コミット `fc4f59e5` [@mathlib2026] の Mathlib v4.36.0) と照合されています。 Mathlib の名前はバージョンごとに変わるため、新しいバージョンでは一部の名前が変更される可能性があります。

## 目標

この章を終えると、次のことができるようになります。

- クラス `Category` とそのユニバース レベル、および表記 `⟶`、`≫`、および `𝟙` を読み取ります。
- 型ユニバース、プレオーダー、モノイドのカテゴリとその逆のカテゴリをLeanで使用します。
- `GrpCat`、`RingCat`、`TopCat` などのバンドルされたカテゴリとその射を操作します。
- 関手と自然変換を定義し、自動化でその公理を証明させます。
- 命題 `HasLimit` からデータ `IsLimit` を伝え、`limit.lift` と `limit.hom_ext` を使用します。
- Leanにおける状態付加、自由群付加および米田補題。
- `#check` および `exact?` を使用してライブラリ内で名前を検索します。
- 有限ポセット間のガロア接続を付加に変換し、その三角形の恒等式をチェックします。

## 前提条件

この章では [[universe-level|universe tables]] と F3 (@def:stl-universe-level) のタイプ `Type u` を使用し、F1 からの Lean の読み取りを行います。 [[category|categories]] および [[opposite-category|opposite category]] (@def:cat-category、@def:cat-opposite)、および [[functor|functors]] および [[natural-transformation|natural translations]] (@def:fnt-functor、@def:fnt-natural) を使用します。また、[[yoneda-lemma|Yoneda lemma]] (@thm:yon-lemma) と制限 (@def:lim-limit) も使用します。第 6 章と第 7 章では、[[adjunction|adjunctions]] および [[galois-connection|Galois links]] (@def:adj-adjunction、@def:adj-galois)、および一般随伴関手定理 (@thm:aft-general) を使用します。
