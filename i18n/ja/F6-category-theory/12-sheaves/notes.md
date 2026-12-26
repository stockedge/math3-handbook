---
title: 注意事項
---

## 歴史

Leray は、連続マップの相同性に関する 1946 年のメモの中で、スペクトル シーケンス [@leray1946] とともに、faisceaux という名前で層を導入しました。彼の束は空間の閉じた集合にモジュールを割り当てました。カルタンのセミナーでは定義が開集合に移行し、@sec:shv-etale のエタレ空間が束を定義する標準的な方法になりました。

コヒーレント層に関するセールの論文は、ザリスキ トポロジーと正則関数 [@serre1955] の層上のモジュールの層を使用して、層を代数幾何学に持ち込みました。 Godement の本により、層理論とそのコホモロジーが標準ツール [@godement1958] になりました。 @prop:shv-exponential の正確な配列は、そのコホモロジーの長い正確な配列の標準的な例を示します。

## どこへ行くのか

G13 は空間上のリングの束からスキームを構築し、G7 は束を形成する品種の規則関数を研究します。 G4 は層を形成する多様体上のスムーズ関数と連動し、G5 は局所的に一定の層をカバー空間に関連付けます。用紙束の状態はカバーのみに依存します。開集合をカバーの概念を備えたカテゴリのオブジェクトに置き換えると、サイト上の層とグロタンディークのトポーズが得られます。

パッケージ `sheaf` は、この章のアルゴリズムを実装しており、そのテストでは、Sierpiński およびスパン スペース上の @sec:shv-sheaves のカウントをチェックします。 $3$ ポイント上のすべての $29$ トポロジで、束化が同じストークを持つ束であることをチェックします。

## マスリブ

Mathlib [@mathlib2026] では、空間の開集合は `TopologicalSpace.Opens`、プレシーフは `TopCat.Presheaf`、シーフは `TopCat.Sheaf` で、条件は `TopCat.Presheaf.IsSheaf` です。 @thm:shv-equalizer のイコライザー形式は `TopCat.Presheaf.isSheaf_iff_isSheafEqualizerProducts` です。接着形式は`TopCat.Presheaf.IsSheafUniqueGluing`、`TopCat.Sheaf.existsUnique_gluing`と`TopCat.Sheaf.eq_of_locally_eq`です。

茎と細菌は `TopCat.Presheaf.stalk` と `TopCat.Presheaf.germ`、@prop:shv-germs-equal は `TopCat.Presheaf.section_ext` です。 @thm:shv-stalks-isoは`TopCat.Presheaf.isIso_iff_stalkFunctor_map_iso`と`TopCat.Presheaf.app_injective_iff_stalkFunctor_map_injective`です。エタレスペースは`TopCat.Presheaf.EtaleSpace`です。層化は `TopCat.Presheaf.sheafify` で、細菌から構築され、`TopCat.Presheaf.toSheafify`、`TopCat.Presheaf.sheafifyStalkIso`、サイトの場合は `CategoryTheory.sheafificationAdjunction` です。

@prop:shv-continuous の連続マップの層は `TopCat.sheafToTypes` と `TopCat.continuousLocal` です。超高層ビルの束は`skyscraperSheaf`です。直接イメージと逆イメージは `TopCat.Presheaf.pushforward` および `TopCat.Presheaf.pullback` であり、付加物 `TopCat.Presheaf.pullbackPushforwardAdjunction` が付いています。 @prop:shv-finite の右側の Kan 拡張は、プレオーダーの Alexandrov トポロジの場合、`Topology.IsUpperSet.isSheaf_of_isRightKanExtension` です。

## その他の書籍

[@tennison1975] は、プレシーブ、シーブ、ストーク、エタレ スペース、およびシーフ化の簡単な紹介です。 [@maclanemoerdijk1992, Chapter II] は、トポーズの最初のステップとして、正像と逆像を使用して空間上の集合の束を扱います。
