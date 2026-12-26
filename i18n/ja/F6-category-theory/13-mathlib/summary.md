---
title: 概要
---

- Mathlib のカテゴリは、射 `X ⟶ Y : Type v` (@def:ctml-category) を持つ `C : Type u` の `Category.{v} C` のインスタンスです。アイデンティティ `𝟙 X` とコンポジット `f ≫ g` があり、矢印の順序で書かれています。小さなカテゴリには `v = u` があり、`Type u` などの大きなカテゴリには 1 ユニバース上のオブジェクトがあります。
- 予約注文は、`homOfLE` と `leOfHom` (@prop:ctml-preorder-thin) による、薄い圏です。モノイドは `SingleObj M` を与え、その反対のカテゴリは `Cᵒᵖ` で、`op` と `unop` になります。
- グループ、リング、モジュール、スペースは、`GrpCat`、`RingCat`、`ModuleCat R`、`TopCat` などのバンドルされたカテゴリを形成します。これらのオブジェクトは、型をインスタンスとパックし、射は準同型射 (@def:ctml-bundled) をラップします。クラス `ConcreteCategory` は `f.hom` と関手 `forget` を与えます。
- 関手と自然変換は構造です。戦術 `cat_disch` は、`@[reassoc]` によって作成された `simp` 補題 `Category.assoc`、`Functor.map_comp`、および `_assoc` 補題を使用して、デフォルトで公理を証明します。
- リミット コーンはデータ `IsLimit` を保持しますが、`HasLimit F` は命題であり、そこから `limit F` が選択されます (@def:ctml-has-limit)。タイプの制限は、`Types.limitCone` (@prop:ctml-types-limits) によるセクションのタイプです。
- 付属物は、単位、カ単位、および三角形の恒等性を備えた構造です。自由群付加は `GrpCat.adj` (@thm:ctml-free-group-adjunction)、米田補題は `yonedaEquiv` (@thm:ctml-yoneda)、さらに一般の随伴関手定理は `D` が局所的に小さいことを求めます。
- `Mathlib/CategoryTheory` フォルダーには、本のピンにある $1140$ ファイルが保持されています。第8章から第12章までの名称は`Monad`、`Preadditive`、`Abelian`、`Monoidal`、`Functor/KanExtension`、`Sites`、`Mathlib/Topology/Sheaves`となっております。
- 単調写像は`Monotone.functor`(@prop:ctml-functor-monotone)による関手、ガロア接続は`GaloisConnection.adjunction`(@thm:ctml-galois-adjunction)による加法です。その三角形のアイデンティティは `Subsingleton.elim` によって保持されます。

## 記号

|記号 |意味 |セクション |
| --- | --- | --- |
| $f \gg g$ |圏の 2 つの射を矢印の順序で合成したもの。最初は左側、次に右側です。 @sec:ctml-categories |
