---
title: 注意事項
---

## 歴史

Kan は 1958 年に随伴関手 [@kan1958] を導入しました。彼の主な例は、@exr:adj-kan のようなアーベル群のテンソル積と Hom のペアであり、極限と限界を対角関数の随伴物として説明しました。フリー グループ、フリー モジュール、およびアーベル化は古いものですが、それぞれに独自の普遍的な特性がありました。カンの定義は、それらはすべて一つの形を持っていることを示しました。

ガロア結合は付加結合よりも古いです。オーレは 1944 年にそれらに名前を付け、それが [@ore1944] を与える閉包演算子と閉要素を研究しました。部分群と中間体の間のガロア理論の対応は最初の例であり、@exr:adj-polarity における関係の極性が一般的な形式です。バーコフは同じ年に極性を使用して完全な格子を構築しました。

ローヴェールは、随伴性は数学 [@lawvere1969] の基礎の基本概念であると主張しました。彼は、量化子 $\exists$ と $\forall$ を、@exr:adj-lawvere と同様に、置換の左と右の随伴として読み取り、集合論の理解についても同様に随伴として記述しました。 Freyd は、アーベル圏 [@freyd1964] に関する著書で一般随伴関手定理を証明しました。彼はまた、一部の自然圏には $\mathsf{Set}$ [@freyd1970] に対する忠実な関手がないため、忘却関手は常に利用できるわけではないことも示しました。マクレーンの本は、随伴関手は [@maclane1998] のあらゆる場所で発生するというスローガンを掲げて、随伴関数を主題の中心的な概念にしました。

## どこへ行くのか

第 7 章では、随伴関手の定理を証明します。つまり、極限を保持し、サイズの条件を満たす関手は左随伴関数を持ちます。このようにして、単語や立方体を使用せずに、自由なグループと @prop:adj-stone-cech の Stone-Čech 圧縮を構築します。第 8 章では、各付加がモナド $G F$ を与え、@sec:adj-galois の閉包演算子がポセットのモナドであることを示します。第 10 章では、@prop:adj-exponential のような $- \times Y$ が右随伴を持つ圏と、モノイダル圏の加群のテンソル Hom 加算を検討します。第 11 章では、関子に沿った制限の随伴物として Kan 拡張を定義し、第 12 章では、リフレクションとしてプレシーフの束を構築します。

パッケージ `galois` は、@alg:adj-galois とガロア接続の閉包演算子による有限ポーズセット間の単調マップの下位随伴および上位随伴を計算します。また、有限カテゴリ間の付加の三角形の同一性もチェックします。そのテストでは、床関数、有限集合間のマップのイメージ、$3$ 点上のすべてのトポロジーのクラトフスキー閉包、および短い単語の自由モノイド付加をチェックします。

## マスリブ

Mathlib [@mathlib2026] では、付属物 `F ⊣ G` は構造体 `CategoryTheory.Adjunction` であり、フィールド `unit` および `counit` と、@def:adj-unit-counit の三角形恒等性 `left_triangle_components` および `right_triangle_components` を持ちます。 @def:adj-adjunction のホム集合の全単射は `Adjunction.homEquiv` であり、`Adjunction.homEquiv_unit` と `Adjunction.homEquiv_counit` は @eq:adj-transpose です。 @thm:adj-unit-counit の 2 つの構造は、`Adjunction.mkOfHomEquiv` と `Adjunction.mkOfUnitCounit` です。 @thm:adj-uniqueは`Adjunction.leftAdjointUniq`、@prop:adj-composeは`Adjunction.comp`、@thm:adj-preserves-limitsは`Adjunction.rightAdjoint_preservesLimits`と`Adjunction.leftAdjoint_preservesColimits`です。自由群付加は `GrpCat.adj`、アーベル化は `abelianizeAdj`、@prop:adj-discrete-indiscrete は `TopCat.adj₂` を伴う `TopCat.adj₁` です。反射サブカテゴリは包含上のクラス `CategoryTheory.Reflective` であり、`compHausToTop.reflective` は @prop:adj-stone-cech であり、反射 `topToCompHaus` が含まれます。ガロア接続は `GaloisConnection` で、`GaloisConnection.adjunction` は予約注文の付属物になります。 @prop:adj-exponential のカレーマップは `ContinuousMap.curry` です。 @thm:adj-adjoint-equivalence は、`Equivalence.toAdjunction` と `Equivalence.adjointifyη` を組み合わせたもので、ユニットを三角形の恒等を満たすものに置き換えます。

## その他の書籍

[@maclane1998, Chapter IV] は、ホムセット、ユニットとカウント、ユニバーサルアローによって付加を定義し、@thm:adj-adjoint-equivalence と @thm:adj-preserves-limits を証明します。 [@riehl2016, Chapter 4] には多くの例があり、@thm:adj-unique と同様に米田補題によって随伴の一意性が証明されています。 [@leinster2014, Chapter 2] は、この章の自由関手とガロア結合を含む初歩的な入門書です。
