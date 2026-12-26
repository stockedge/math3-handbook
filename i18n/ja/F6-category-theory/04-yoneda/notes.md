---
title: 注意事項
---

## 歴史

ケイリーは 1854 年に、@thm:yon-cayley [@cayley1854] の左乗算によって、すべてのグループが順列のグループであることを示しました。オブジェクトがそのオブジェクトへのマップによって認識されることの証明は、一般的なカテゴリにおける同じ議論です。米田氏は1950年代初頭にそれを発見した。モジュールの相同性に関する彼の 1954 年の論文では、@exr:yon-ext のように、正確な配列のクラスによってグループ $\operatorname{Ext}^n$ が定義されており、そこには @thm:yon-lemma の全単射がモジュール [@yoneda1954] の関手として現れています。マクレーンはパリで米田からこの補題を聞き、それに名前を付けました。彼の本には、@thm:yon-lemma [@maclane1998] という形で記載されています。グロタンディークは、表現可能な関手を代数幾何学の主要なツールとし、点の関手を通じて空間を研究しました。ケリーは、@exr:yon-enriched [@kelly1982] の線形カテゴリなど、強化されたカテゴリの補題を証明しました。

普遍的性質は補題よりも古いものです。 @ex:yon-universal の自由群、テンソル積、および分数体は、それぞれ 1950 年以前に定義され、それぞれの一意性証明が再度記述されました。 @thm:yon-unique はそれらすべてをカバーする唯一の証拠です。

## どこへ行くのか

第 5 章では、表現としての限界とコリミットを定義します。ダイアグラムの限界は、その上の円錐のプレ層を表します。 @sec:yon-elements の要素のカテゴリは、表現可能なプレシーブからプレシーブを構築するコリミットのインデックスです。第 6 章では、ホム集合の自然全単射による随伴関数を定義し、米田補題は自然同型まで随伴関数が一意であることを示しています。第 12 章では、@ex:yon-presheaves の連続関数のプレシーブなど、接着条件を備えたシーブ、プレシーブについて検討します。第 13 章では、この章の Mathlib 名を説明します。

パッケージ `yoneda` は、有限カテゴリに基づいてプレシーブを構築し、検索によって自然な変換をリストし、要素のカテゴリを構築します。これにより、@thm:yon-lemma と @thm:yon-elements は有限テストになります。

Mathlib [@mathlib2026] では、米田埋め込みは `CategoryTheory.yoneda : C ⥤ Cᵒᵖ ⥤ Type v` であり、`Yoneda.fullyFaithful` は、@thm:yon-embedding と同様に完全に忠実であると述べています。 @thm:yon-lemma の全単射は `yonedaEquiv` で、`𝟙 X` の値に変換を送信します。両方の変数の自然性は同型 `yonedaLemma` です。共変バージョンは `coyoneda` および `coyonedaEquiv` です。 `X` によるプレシーフ `F` の表現は、自然な全単射 `homEquiv` を伴う構造 `F.RepresentableBy X` であり、`F.IsRepresentable` はそれが存在することを示します。 @thm:yon-uniqueは`RepresentableBy.uniqueUpToIso`です。要素のカテゴリは `Functor.Elements` で、フィールドは `obj` および `val` です。 Mathlib は矢印を逆にします。プレシーフの場合、`(X, x)` から `(Y, y)` への `F.Elements` の射は、`C` の射 `Y ⟶ X` です。したがって、@thm:yon-elements の終端オブジェクトは Mathlib の初期オブジェクトであり、定理は `Functor.Elements.isInitialOfRepresentableBy` を伴う `Functor.Elements.hasInitial_iff_isRepresentable` になります。

## その他の書籍

[@maclane1998, Section III.2] では米田補題の証明と普遍要素について議論し、セクション III.1 では普遍矢印を扱います。 [@riehl2016, Chapter 2] は、表現可能な関手、米田補題、要素の範疇を多くの例とともに長く扱います。 [@leinster2014, Chapter 4] では、この章と同じ例を使用して基本的な説明を提供します。 [@kelly1982] は、強化されたカテゴリの補題を与えます。
