---
title: 注意事項
---

## 歴史

2020 年の Mathlib 論文では、Lean 3 [@mathlib2020] のライブラリについて説明しています。 2019 年 12 月、そのフォルダー `category_theory` には、極限と限界、モナド付加およびモノイド カテゴリを含む $6299$ 行のコードと $1560$ 宣言が含まれていました。この論文では、@sec:ctml-bundled の選択、つまりセミバンドル形式 `group X` の構造のクラス、およびその証明にバンドルされた射について説明しています。また、@sec:ctml-automation の自動化にも名前が付けられています。圏理論ライブラリの多くの構造の公理には、関数性と自然性の証明を省略できるように、戦術 `tidy` を実行する自動パラメータ `obviously` がありました。属性 `reassoc` は、`simp` の `_assoc` 補題を作成しました。

その後、Mathlib は Lean 4 に移植され、この本には Lean 4 ライブラリ [@mathlib2026] のバージョンが掲載されています。そこでは、公理のデフォルトの証明は `cat_disch` であり、これは `aesop_cat` (戦術 `aesop` のルール セット) を実行します。 `Type u` およびバンドルされたカテゴリの射は、関数と準同型を中心とした `TypeCat.Hom` や `GrpCat.Hom` などの構造です。 `TypeCat.Hom` は、関数を保持する 1 フィールド構造である `TypeCat.Fun` を保持します。

## どこへ行くのか

F7 型理論では、Leanがチェックするルール (その中には @sec:ctml-categories のユニバース) が記述されており、F24 大規模形式化では、Mathlib などの大規模ライブラリの管理が扱われます。 `Math3/F6` のLean ファイルは、本の各章をこの章の名前に結び付けます。 Mathlib でさらに読み込むには、@fig:ctml-map のファイルから開始して、そのインポートに従います。

## マスリブ

この章の各セクションでは、独自の定義に名前を付けています。定義は次のように関連付けられています: `CategoryTheory.Category` から @def:ctml-category。 `CategoryTheory.Bundled`、`CategoryTheory.ConcreteCategory`、`GrpCat`から@def:ctml-bundled。 `CategoryTheory.Limits.HasLimit`から@def:ctml-has-limit。結果は次のように同順位です: `CategoryTheory.Limits.Types.limitCone` から @prop:ctml-types-limits、`GrpCat.adj` から @thm:ctml-free-group-adjunction、および `CategoryTheory.yonedaEquiv` から @thm:ctml-yoneda。このプロジェクトは、`Monotone.functor` を @prop:ctml-functor-monotone に、`GaloisConnection.adjunction` を @thm:ctml-galois-adjunction に接続します。

## その他の書籍

Mathlib の論文 [@mathlib2020] は、その作成者によるライブラリの設計と、その型クラスおよび名前の規則について説明しています。 Mathlib のドキュメントは、この本で固定されている [@mathlib2026] バージョンのソースから生成され、各章の名前とそのステートメントとそのファイルがリストされています。
