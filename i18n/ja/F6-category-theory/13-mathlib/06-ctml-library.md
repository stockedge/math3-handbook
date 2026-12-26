---
title: 図書館を読む
---

このセクションでは、`Mathlib/CategoryTheory` フォルダーをマップし、その中の第 8 章から第 12 章の名前を付け、名前を検索する方法を示します。 Mathlib の選択が本の選択と異なる箇所で終わります。

## フォルダー

本のピンにある `Mathlib/CategoryTheory` フォルダーには、$1140$ Lean ファイルが保存されています。そのうちの $57$ が一番上にあり、その中には `Iso.lean`、`NatTrans.lean`、`Equivalence.lean`、`Yoneda.lean` があり、その他は $60$ フォルダーを埋めています。 @fig:ctml-folders は最大のフォルダーを示します。短いスクリプトは各フォルダーのファイルをカウントします。

```python
import os
from collections import Counter

root = "Mathlib/CategoryTheory"
count = Counter()
for folder, _, files in os.walk(root):
    top = os.path.relpath(folder, root).split(os.sep)[0]
    count[top] += sum(f.endswith(".lean") for f in files)
for name, n in count.most_common(15):
    print(n, name)
```

エントリ `"."` は先頭に $57$ ファイルを収集し、他の各エントリはそのサブフォルダのファイルを含むフォルダです。スクリプトは、最上位フォルダーと $14$ 最大フォルダーを印刷します。

::: figure fig:ctml-folders {fig=f6-ctml-folders width=0.95}
本のピンにある $14$ の Mathlib/Category Theory の最大フォルダー (サブフォルダーを含むLean ファイルの数)。 Limits には $214$ ファイル、サイト $119$ およびモノイド $100$ があります。色付きのバーは、第 1 章、2 章、5 章、6 章、7 章、9 章、10 章、11 章、および 12 章の定義を保持するフォルダを示しています。$14$ フォルダには、$1140$ ファイルの $827$ が保持されています。
:::

第 8 章から第 12 章までの名前はこれらのフォルダーにあります。

- *モナド* (第 8 章) は `Monad` にあります。構造体 `Monad` とその単位 `Monad.η` および乗算 `Monad.μ`、代数 `Monad.Algebra`、圏 `Kleisli`、および付加物のモナド `Adjunction.toMonad`。
- *アーベル カテゴリ* (第 9 章) は `Preadditive` および `Abelian` にあります。クラス `Preadditive` および `Abelian`、`Limits.kernel` および `Limits.cokernel` は `Limits` にあります。
- *モノイドおよび閉じたカテゴリ* (第 10 章) は、`Monoidal`: クラス `MonoidalCategory`、クラス `BraidedCategory`、およびサブフォルダー `Monoidal/Closed` にあり、$14$ ファイル、クラス `MonoidalClosed` および内部ホーム `ihom` を含みます。先頭には`Closed`というフォルダはありません。デカルト閉カテゴリは、`MonoidalClosed` を含む `CartesianMonoidalCategory` です。
- *Kan 拡張* (第 11 章) は `Functor/KanExtension` にあり、$13$ ファイル: `Functor.LeftExtension`、`Functor.IsLeftKanExtension`、および付属の `Functor.lanAdjunction` です。
- *層* (第 12 章) は、`GrothendieckTopology` を持つカテゴリ上の層の場合は `Sites` にあり、空間上の層の場合は $30$ ファイルを持つ `Mathlib/Topology/Sheaves` にあります: `TopCat.Sheaf` および `TopCat.Presheaf.stalk`。

## 名前を探す

コマンド `#check` は、名前のタイプを暗黙の引数とともに出力します。名前の前に `@` を付けると、新しいユニバース名 `u_1` および `u_2` を使用して、ステートメントを 1 つの ∀ 式として出力します。

```lean
#check @Category.assoc
```

Leanは公理のステートメントで答えます。オブジェクト `W X Y Z` と射 `f`、`g`、`h` については、方程式 `(f ≫ g) ≫ h = f ≫ g ≫ h` です。戦術 `exact?` は、目標を達成する用語をライブラリで検索し、出力します。コンテキスト内での事前注文 ℕ の射 `f : m ⟶ n` をもつゴール `m ≤ n` を考えます。次に、@prop:ctml-preorder-thin の `leOfHom f` などのプルーフを見つけ、エイリアス `f.le` を出力する可能性があります。

名前は規則に従っているため、多くの場合推測できます。定理はステートメントにちなんで命名され、小文字にアンダースコアが付きます。 `Functor.map_comp` は、`map` が `comp` を保存することを示し、`limit.hom_ext` は射の `limit F` への拡張性です。構造体またはクラスには、`IsLimit` や `HasLimit` など、大文字の名前が付けられます。 `_assoc`で終わる名前は`@[reassoc]`に由来しています。 `Iso` が付いた名前は、@def:cat-isomorphism の Mathlib の構造である `X ≅ Y` の同型に関するものです。

## Mathlib が書籍と異なる点

1. *ホム集合は宇宙に住んでいます。* この本では、各 $\operatorname{Hom}(X, Y)$ が集合である局所的な小さなカテゴリを求めています。 Mathlib は、各 `X ⟶ Y` がカテゴリで固定された 1 つのユニバース `Type v` に存在することを要求します。この本のセットは `Type v` のタイプになり、クラス `LocallySmall.{w}` は圏を別のユニバースと比較します。
2. *型の射はラップされます。* `Type u` の射は、関数自体 (@sec:ctml-categories) ではなく、`↾f` によって作成された関数の周囲の構造 `TypeCat.Hom` の項です。
3. *オブジェクトがバンドルされています* この本の$\mathsf{Grp}$にはオブジェクトとしてグループが含まれています。 Mathlib では、そのオブジェクトは `GrpCat` 型の構造体であり、射は準同型をラップしており、バンドルされていないライブラリへのパスは `GrpCat.of`、`f.hom`、および `GrpCat.ofHom` (@sec:ctml-bundled) を経由します。
4. *コンポジットは矢印の順に進みます。* この本の $g \circ f$ は `f ≫ g` であり、この本の関手の $G \circ F$ は `F ⋙ G` です。
5. *存在はデータとは別のものです。* この本は「限界」と言い、次に独自の同型写像に至るまでの「限界」について語っています。 Mathlib は命題 `HasLimit F` をデータ `IsLimit` から分離し、`limit F` が選択肢 (@sec:ctml-limits) になります。

これらはいずれも本書の定理を変えるものではありません。彼らはステートメントの記述方法を変更し、本が暗黙的に残したLean ハンドル ユニバース、ラッパー、および選択の証明を作成します。

::: check chk:ctml-library
1. 本のピンにある第 8 章の定義はどのフォルダーにありますか?また、サブフォルダーを含めたファイルの数はいくつありますか?
2. `#check @Functor.map_comp` は言葉で何を印刷しますか?
3. この本の $X$ および $Y$ グループの $\operatorname{Hom}(X, Y)$ は Mathlib ではどのように表示されますか?
:::
