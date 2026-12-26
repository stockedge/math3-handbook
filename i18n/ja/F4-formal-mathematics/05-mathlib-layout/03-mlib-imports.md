---
title: 輸入と輸入グラフ
---

Lean ファイルは、それを宣言するファイルが直接または他のファイルを通じてインポートされた場合にのみ、宣言を使用できます。前の章の `import Mathlib` 行は、ライブラリの 8712 個の各ファイルをインポートするファイル `Mathlib.lean` をインポートします。

## ファイルのヘッダー

線形マップの A1 のランク帰無定理は、ファイル `Mathlib/LinearAlgebra/FiniteDimensional/Lemmas.lean` の 173 行目にある `LinearMap.finrank_range_add_finrank_ker` です。ファイルは次の行で始まります。

```text
/-
Copyright (c) 2019 Chris Hughes. All rights reserved.
Released under Apache 2.0 license as described in the file LICENSE.
Authors: Chris Hughes
-/
module

public import Mathlib.LinearAlgebra.Dimension.DivisionRing
public import Mathlib.LinearAlgebra.Dimension.FreeAndStrongRankCondition
public import Mathlib.LinearAlgebra.FiniteDimensional.Basic
public import Mathlib.Tactic.IntervalCases

/-!
# Finite-dimensional vector spaces

This file contains some further development of finite-dimensional vector spaces, their dimensions,
and linear maps on such spaces.

Definitions are in `Mathlib/LinearAlgebra/FiniteDimensional/Defs.lean`
and results that require fewer imports are in `Mathlib/LinearAlgebra/FiniteDimensional/Basic.lean`.
-/

@[expose] public section

assert_not_exists Monoid.exponent Module.IsTorsion
```

Mathlib の各ファイルはこの形式になっています。コメントには著作権、ライセンス、作者が記載されています。 `module` という単語は、ファイルがLeanのモジュール システムを使用していることを示します。その宣言は、パブリックとしてマークされていない限りプライベートであり、`public section` は、後続のすべての宣言をマークします。属性 `@[expose]` を使用すると、他のファイルで定義を展開することもできます。 `public import` は、インポートされた宣言をこのファイルをインポートする各ファイルに渡し、プレーン `import` はこのファイル用に宣言を保持します。 `/-!` で始まるコメントはモジュールについて説明しており、Web 上のドキュメント ページはそのようなコメントから作成されています。

最後の行はテストです。コマンド `assert_not_exists` は、指定された宣言がスコープ内にある場合は失敗します。ここでは、ファイルがモノイドの指数やねじりモジュールに依存してはならないと述べています。このようなインポートを追加する他の場所の変更により、この行は失敗し、変更の作成者は、ファイルのインポートのコストが高くなったと認識します。

## インポートグラフ

::: definition def:mlib-import-graph (Import graph) {lean="none: a graph made from the headers of the files, not a declaration"}
ライブラリの **インポート グラフ** は、ファイル $a$ がファイル $b$ をインポートする場合、各ファイルの頂点と辺 $a \to b$ を持つ有向グラフです。 Lean はサイクルを閉じるインポートを拒否するため、グラフにはサイクルがありません。ファイルの *深さ* は、ライブラリのファイルをインポートしない場合は $0$ で、それ以外の場合は、インポートするファイルの最大の深さより 1 つ大きくなります。
:::

Lean 自体のファイルなど、ライブラリの外部からのインポートは頂点ではありません。ファイルは、グラフ内のパスによって到達できるファイルの宣言を使用できます。グラフには周期がないため、深さが明確であり、直接的な意味を持ちます。

::: proposition prop:mlib-depth (Depth is the longest path) {lean="none: a fact about finite graphs, used here for files"}
サイクルのない有限有向グラフでは、頂点 $a$ の深さは、$a$ から始まるパスの最大長になります。各エッジ $a \to b$ では、$a$ の深さは $b$ の深さよりも大きくなります。
:::

::: proof
サイクルのないグラフ内のパスは頂点を 2 回訪問することはありません。そのため、$a$ からのパスはグラフの頂点よりもエッジが少なく、$a$ からの最長のパスが存在します。その長さを $\ell(a)$ とします。 $\ell(a)$ で誘導を使用します。 $\ell(a) = 0$ の場合、$a$ にはエッジアウトがなく、その深さは $0$ です。それ以外の場合、$b$ からの最長パスが続く各エッジ $a \to b$ は、$a$ からのパスであるため、$\ell(b) + 1 \le \ell(a)$ になります。 $a$ からの最長パスは、あるエッジ $a \to b$ から始まり、$b$ からのパスが続くため、この $b$ については $\ell(a) \le \ell(b) + 1$ になります。したがって、$\ell(a)$ は、エッジ $a \to b$ にわたる $\ell(b) + 1$ の最大値であり、そのような各 $b$ には $\ell(b) < \ell(a)$ があります。帰納法により、$\ell(b)$ は $b$ の深さであるため、定義により $\ell(a)$ は $a$ の深さになります。 2 番目の主張は、不等式 $\ell(b) + 1 \le \ell(a)$ です。
:::

深さはビルドにとって重要です。ファイルは、インポートするすべてのファイルの後でのみコンパイルできるため、十分なコアがあれば、深さ $d$ のファイルは、それよりも深さの低いファイルの後に同時にコンパイルされます。最大の深さは、次々にコンパイルする必要があるファイルの最長チェーンの長さです。

## グラフのカウント

プログラム `examples/F4/mathlibstats` は、Mathlib のチェックアウトを読み取り、インポート グラフを計算します。その関数 `Imports` は各ファイルのヘッダーを読み取ります。コメントと単語 `module`、`public`、`meta` をスキップし、インポートではない最初の行で停止します。

::: algorithm alg:mlib-count (インポートグラフの深さ)
1. ライブラリのファイルが与えられ、それぞれにインポートが含まれる
2. 深さがまだ不明な各ファイル $a$ については、$a$ にアクセスしてください。
3. $a$ にアクセスするには: $a$ をビジーとしてマークし、$d \leftarrow 0$ にさせます
4. |ライブラリのファイルである $a$ のインポート $b$ ごとに
5. | | $b$ の深さが不明で、$b$ がビジーな場合は停止します。インポートにはサイクルがあります。
6. | | $b$ の深さが不明な場合は、$b$ にアクセスしてください。
7. | | $d \leftarrow \max(d, \operatorname{depth}(b) + 1)$させてください
8. | $\operatorname{depth}(a) \leftarrow d$を設定
:::

各ファイルは 1 回アクセスされ、各インポートが一度に確認されるため、時間はファイル数とインポート数に比例します。囲碁では:

```go file=examples/F4/mathlibstats/mathlibstats.go region=depth
// Depths gives each file its depth in the import graph: 0 for a file that
// imports no file of the library, and otherwise one more than the largest
// depth of the files that it imports. Imports from outside the library,
// such as Lean itself, do not count.
func Depths(files map[string]*File) (map[string]int, error) {
    depth := map[string]int{}
    busy := map[string]bool{}
    var visit func(m string) (int, error)
    visit = func(m string) (int, error) {
        if d, ok := depth[m]; ok {
            return d, nil
        }
        if busy[m] {
            return 0, fmt.Errorf("import cycle through %s", m)
        }
        busy[m] = true
        d := 0
        for _, im := range files[m].Imports {
            if _, ok := files[im]; !ok {
                continue
            }
            e, err := visit(im)
            if err != nil {
                return 0, err
            }
            d = max(d, e+1)
        }
        depth[m] = d
        return d, nil
    }
    for m := range files {
        if _, err := visit(m); err != nil {
            return nil, err
        }
    }
    return depth, nil
}
```

プログラムのテストは、インポートのひし形の 4 つのファイルからなる小さなライブラリ `tiny` でそれをチェックします。一番下に `Logic.Basic`、その上に `Order.Basic` と `Algebra.Group`、そして一番上に `Algebra.Order` があり、両方をインポートします。深さは 0、1、1、2 です。2 つのパスが下のファイルを共有しているため、上のファイルの深さは 3 ではなく 2 になります。

テスト `TestMathlib` は、ピンのチェックアウト時に同じコードを実行します。次のようなカウントが見つかりました。インポートでは、両方のファイルがライブラリにある場合にのみカウントされます。

```text
files 8712, lines 2368060, imports 23893
mean depth 77.7, deepest Mathlib.NumberTheory.ModularForms.DimensionFormulas.LevelOne at 178
depth of Mathlib.LinearAlgebra.FiniteDimensional.Lemmas 85, files it needs 1394
```

ファイルのライブラリからのインポートは平均 3 件未満ですが、チェーンは長くなります。 @fig:mlib-import-depth は、各深さのファイルの数を示します。深さ 6 の下には、`Tactic`、`Lean`、`Util` の 41 個のファイルがあり、ほとんどがリンターです。深さ 6 には `Mathlib.Init` があり、リンターをインポートして、その上の各ファイルにリンターが含まれるようにします。 `Mathlib.Init` のみをインポートする 193 個のファイル (そのうち 109 個の戦術) では、深さ 7 でスパイクが発生します。ライブラリの半分は深さ 54 と深さ 98 の間にあります。

::: figure fig:mlib-import-depth {fig=f4-mlib-import-depth width=0.9}
ピンにおけるインポート グラフの各深さの Mathlib のファイル数。破線は平均深さ、77.7 です。色付きのバーには、階数帰無定理のファイルが深さ 85 に保持されています。最も深いファイルの深さは 178 です。
:::

@fig:mlib-imports-slice は、階数帰無定理のファイルの下の最初の 2 つのレベルを示します。 4 つのインポートにより、リング上のモジュールの次元から、制限された数値のケースを実行する戦術まで、さらに 12 個のファイルが生成されます。

::: figure fig:mlib-imports-slice {fig=f4-mlib-imports-slice width=0.85}
ファイル `FiniteDimensional.Lemmas`、その 4 つのインポート、およびこれらがインポートする 12 個のファイル。接頭辞 `Mathlib.LinearAlgebra.` は名前から除外されます。これらのレベル以下では、ファイルには合計 1394 個のファイルが必要です。
:::

## 輸入にかかる費用

ファイルをインポートするとは、ファイルとその下の各ファイルのコンパイルされた形式をロードすることです。インポートするファイルが少ないほど、起動が速くなります。このファイルは、定理の 1 つのファイルをインポートします。

```lean
import Mathlib.LinearAlgebra.FiniteDimensional.Lemmas

#check LinearMap.finrank_range_add_finrank_ker
```

```text
LinearMap.finrank_range_add_finrank_ker.{u, v, v'} {K : Type u} {V : Type v} [Ring K] [HasRankNullity.{v, u} K]
  [StrongRankCondition K] [AddCommGroup V] [Module K V] {V₂ : Type v'} [AddCommGroup V₂] [Module K V₂]
  [Module.Finite K V] (f : V →ₗ[K] V₂) : Module.finrank K ↥f.range + Module.finrank K ↥f.ker = Module.finrank K V
```

このステートメントは A1 よりも一般的です。スカラーはモジュールに 2 つの条件を持つリング `K` を形成し、フィールドには両方の条件があるため、A1 の各ベクトル空間をカバーします。本書のサーバーでは、他のジョブによる高負荷のもとで、このファイルのチェックに 14 ～ 17 秒かかり、2.2 GB のメモリが必要でした。 `import Mathlib` の後の同じ `#check` には 29 ～ 41 秒かかり、6.6 GB かかりました。

狭いインポートにはリスクがあります。インポートするファイルに名前が含まれている必要があります。ファイル `Dimension.RankNullity` (名前は正しいようですが) は深さ 82 にあり、`FiniteDimensional.Lemmas` をインポートしません。

```text
import Mathlib.LinearAlgebra.Dimension.RankNullity

#check LinearMap.finrank_range_add_finrank_ker
#check Real.pi
```

```text
error: Unknown constant `LinearMap.finrank_range_add_finrank_ker`
error: Unknown identifier `Real.pi`
```

独自のプロジェクトの場合は、`import Mathlib` が簡単な選択であり、本書ではそれを使用しています。ファイルへの変更は、グラフ内のその上にある各ファイルの新しいコンパイルを意味するため、Mathlib 自体は狭い範囲でインポートする必要があります。 8712 個のファイルのうち、7933 個は `Mathlib.Order.Basic` を直接または他のファイルを通じてインポートし、1673 個は階数帰無定理のファイルをインポートします。 `Order.Basic` を変更すると、ライブラリのほぼ全体が再度コンパイルされます。これが、Mathlib が `lake exe cache get` がダウンロードするコンパイル済みファイルのキャッシュを持っている理由であり、レビュー担当者がロー ファイル内の新しいインポートごとに質問する理由です。

::: check chk:mlib-imports
1. ファイル `Mathlib.Algebra.Group` が `Mathlib.Order.Basic` もインポートする場合、`tiny` の 4 つのファイルの深さを指定します。
2. 2 つのファイルが相互にインポートされている場合、ファイルの深さを計算できないのはなぜですか?
3. ファイル `Mathlib.Order.Basic` の上には 7933 個のファイルがあります。他のファイルがインポートしないファイルに変更を加えた後、再度コンパイルする必要があるファイルはどれですか?
:::
