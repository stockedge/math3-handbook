---
title: 注意事項
---

## 歴史

トポロジーから圏論に限界が生じました。アイレンベルクとステーンロッドは、空間のチェヒ ホモロジーを、その有限の開いたカバーの神経のホモロジー グループの逆極限として構築しました。彼らはまた、グループと空間の逆制限と直接制限に体系的な処理 [@eilenbergsteenrod1952] を与えました。これらはタワーと有向システム、@sec:lim-general および @sec:lim-filtered の形状の限界でした。リング $\mathbb{Z}/p^n$ の逆極限としての $p$ 進整数は、同じ考え方の古い例です。

Kan は、随伴関手 [@kan1958] を紹介した論文の中で、任意の小カテゴリからの関手の極限と限界を定義しました。彼は、@exr:lim-kan のように、対角関手の右随伴として極限を記述し、その左随伴としてコリミットを記述しました。プロダクト、イコライザー、プルバック、およびそれらのデュアルは 1 つの概念の特殊なケースとなり、@thm:lim-products-equalizers は一般的なステートメントになりました。 Mac Lane の本は、この章で使用する円錐、限界、および完全なカテゴリの言語を修正し、集合のフィルタリングされた極限が有限極限 [@maclane1998] と可換であることを証明しました。

## どこへ行くのか

第 6 章では、随伴関手について定義し、右随伴関数が極限を保持し、左随伴関数が極限を保持することを証明します。これは、@prop:lim-grp-creates の忘却関手によって制限が維持される理由を説明し、@sec:lim-preservation の失敗も説明します。第 7 章では、完全圏を使用して随伴関数を構築します。随伴関手の定理には制限が必要であり、フレイドの定理は小さな完全圏が事前順序であることを示しています。第 9 章では、@sec:lim-products のように、有限積が余積でもあるアーベル圏のカーネルとコーカーネルを研究します。第 12 章では、イコライザー条件によって層を定義し、@sec:lim-filtered のフィルタリングされたコリミットによってその茎を定義します。 G5 は、2 つの開集合の和集合の基本群を群のプッシュアウト、つまり @ex:lim-pushouts の結合された自由積として計算します。

`finlim` パッケージは、互換性のあるファミリの検索と Union-find によって、有限集合の有限図の極限と限界を計算します。これは総当たりで円錐の普遍的なプロパティをチェックし、そのテストでは小さな例で @thm:lim-products-equalizers と @thm:lim-filtered-commute をチェックします。

Mathlib [@mathlib2026] では、`F : J ⥤ C` 上の円錐は `CategoryTheory.Limits.Cone F` で、円錐は `Cocone F` です。円錐が極限であることの証明は `IsLimit c` の項であり、`IsLimit.uniqueUpToIso` は @thm:lim-unique です。クラス `HasLimit F` は制限が存在することを示しており、`limit F` が選択されたものです。特殊な形状には、`prod X Y` と `coprod X Y`、`equalizer f g` と `coequalizer f g`、`pullback f g` と `pushout f g` という独自の名前が付いています。述語 `IsPullback` は正方形がプルバックであることを示し、`IsPullback.paste_horiz` は @prop:lim-pasting の半分です。終端オブジェクトは `IsTerminal T` で、射は `IsTerminal.from`、一意性は `IsTerminal.hom_ext` です。完全なカテゴリには `HasLimits C` があり、`has_limits_of_hasEqualizers_and_products` には @thm:lim-products-equalizers があります。保存と作成はクラス `PreservesLimit K F` および `CreatesLimit K F` であり、`CreatesLimit` は @def:lim-preserves と同様に制限の反映を拡張します。フィルタリングされたカテゴリは `IsFiltered J` で、@thm:lim-filtered-commute はインスタンス `colimitLimitToLimitColimit_isIso` です。スペースの場合、`TopCat.limitCone` は @thm:lim-top の制限を構築し、`TopCat.limit_topology` および `TopCat.colimit_topology` はトポロジを最初と最後のトポロジとして識別します。

## その他の書籍

[@maclane1998, Chapter III] は限界とコリミットを定義し、積とイコライザーがすべての限界を与えることを証明し、第 IX 章ではフィルタリングされたコリミットと有限限界によるその整流を扱います。 [@riehl2016, Chapter 3] は、多くの例で制限、限界、保存と作成をカバーし、@exr:lim-compactly-generated のスペースの便利なカテゴリについて説明します。 [@leinster2014, Chapter 5] は基本的なアカウントであり、同じ例がセット、グループ、スペースに含まれています。
