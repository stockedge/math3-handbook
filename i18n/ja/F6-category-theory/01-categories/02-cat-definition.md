---
title: カテゴリと交換図
---

@sec:cat-opening は、4 冊の本の矢印が共有する 3 つの事実を発見しました。それらは構成され、構成は連想的であり、各オブジェクトには同一性があります。このセクションでは 3 つの事実を定義とし、その定義を以前の書籍の圏に基づいて確認します。

## 定義

::: definition def:cat-category (カテゴリ)
**カテゴリ** $\mathcal{C}$ は次のデータで構成されます。

1. クラス $\operatorname{ob} \mathcal{C}$。その要素は $\mathcal{C}$ の *オブジェクト* です。
2. 2 つのオブジェクト $X$ および $Y$ ごとに、要素が $X$ から $Y$ までの**射**であるセット $\mathcal{C}(X, Y)$。 $f \in \mathcal{C}(X, Y)$ を $f \colon X \to Y$ と書き、$X$ を $f$ の *ソース*、$Y$ を *ターゲット* と呼びます。
3. 3 つのオブジェクト $X$、$Y$、$Z$ ごとに、$f \colon X \to Y$ と $g \colon Y \to Z$ を射 $g \circ f \colon X \to Z$ に送信する *合成*。
4. 各オブジェクト $X$、射 $1_X \colon X \to X$、$X$ の **恒等射**。

これらのデータは 2 つの公理を満たします。

1. 結合性: すべての $f \colon W \to X$、$g \colon X \to Y$、および $h \colon Y \to Z$ の $h \circ (g \circ f) = (h \circ g) \circ f$。
2. ID: すべての $f \colon X \to Y$ の $1_Y \circ f = f$ および $f \circ 1_X = f$。

また、各射が 1 つのソースと 1 つのターゲットを持つように、セット $\mathcal{C}(X, Y)$ が異なるペア $(X, Y)$ に対して素であることも要求します。
:::

::: lean def:cat-category
:::

セット $\mathcal{C}(X, Y)$ は、$X$ から $Y$ までの **ホームセット** です。多くの書籍では $\operatorname{Hom}(X, Y)$ と表記され、不明瞭な場合はカテゴリ名が添え字として付けられます。射影は *矢印* とも呼ばれ、この章のほとんどのカテゴリでは、それらはある種のマップです。すべてのセットのクラスと同様、オブジェクトのクラスはセットとしては大きすぎる場合があります。 @sec:cat-size はこの点に戻ります。

コンポジット $g \circ f$ は、$f$ のターゲットが $g$ のソースである場合にのみ定義されます。関数としては、「$f$ の後の $g$」と読みます。最初は $f$、次に $g$ です。 $g \circ f$ の場合は $gf$ とも書きます。 Mathlib は別の順序を書き込みます。その `f ≫ g` は、我々の $g \circ f$ です。

## 可換図

公理は射間の方程式であり、そのような方程式を最もよく示すのは画像です。図は、オブジェクトを点として表し、射をそれらの間の矢印として表したものです。

::: definition def:cat-commutative-diagram (Commutative diagram) {lean="none: this library has only the commutative square, not a commutative diagram of any shape"}
カテゴリ内のダイアグラムは、点と矢印として描かれたオブジェクトとそれらの間の射のセットです。 **可換図** は、同じ始点と同じ終点を持つ任意の 2 つの矢印の経路が同じ合成を持つ図です。
:::

可換図の場合、図は「可換」であると言います。 $h = g \circ f$ の場合、$f \colon X \to Y$、$g \colon Y \to Z$、$h \colon X \to Z$ の三角形が可換になります。 $g \circ f = v \circ u$ の場合、$f \colon A \to B$、$g \colon B \to D$、$u \colon A \to C$、$v \colon C \to D$ の正方形が通勤します。オブジェクトにおける長さ 0 のパスがそのアイデンティティであるため、可換図のループ $e \colon X \to X$ は、そのループが除外されると述べない限り、$1_X$ でなければなりません。

@fig:cat-axioms は 2 つの公理を可換図として描画します。左側のパネルでは、2 つのコンポジットを通る $W$ から $Z$ へのパスが結合則の両側です。公理は、図全体が可換であると述べています。右側のパネルでは、各三角形の片側にアイデンティティがあります。

::: figure fig:cat-axioms {fig=f6-cat-axioms width=0.95}
可換図としての圏の公理。左: 結合性、$h \circ (g \circ f) = (h \circ g) \circ f$。曲がった矢印は $g \circ f$ と $h \circ g$ で、長い矢印は共通の値です。右: アイデンティティ法 $1_Y \circ f = f$ および $f \circ 1_X = f$。プログラムは、2 つと 3 つの要素のセット間のすべての関数について、両方の法則をチェックします。
:::

結合性には有益な効果があります。$n$ 射の合成には括弧が必要ありません。証明は結合法則のみを使用するため、群の $n$ 要素の積 (A3) の帰納法と同じです。したがって、$h \circ g \circ f$ と $f_n \circ \dots \circ f_1$ と書きます。

## これまでの書籍の圏

以下のそれぞれがカテゴリです。それぞれにおいて、合成は関数の合成であり、同一性は同一性関数です。 2 つの公理は関数 (F1) に対して成立するため、成立します。証明が必要なのは、2 つの射の合成が再び射であること、および恒等関数が射であることだけです。

::: example ex:cat-concrete (構造を持つ集合のカテゴリ)
1. $\mathsf{Set}$: オブジェクトはすべて集合であり、$X$ から $Y$ までの射は関数 $X \to Y$ です。
2. $\mathsf{Grp}$: 群と群準同型。 $g(f(ab)) = g(f(a) f(b)) = g(f(a)) g(f(b))$ 以降、準同型の合成は準同型です。
3. $\mathsf{Ab}$: アーベル群と群準同型。
4. $\mathsf{Ring}$: $1$ とリング準同型を持つリング。これにより、$1$ が $1$ に送信されます (A4)。 $\mathsf{CRing}$: 可換環と環準同型。
5. $\mathsf{Vect}_K$: フィールド $K$ および $K$ 線形マップ上のベクトル空間 (A1)。より一般的には、$\mathsf{Mod}_R$: リング上のモジュール $R$ およびモジュール準同型 (A4)。
6. $\mathsf{Top}$: 位相空間と連続マップ。 $(g \circ f)^{-1}(U) = f^{-1}(g^{-1}(U))$ (G1) 以降、連続マップの合成は連続的です。
7. $\mathsf{Pos}$: 部分的に順序付けされたセットとモノトーン マップ。$x \le y$ の場合は必ず $f$ を $f(x) \le f(y)$ にマップします。
8. $\mathsf{Mon}$: モノイドとモノイド準同型。積を尊重し、$1$ を $1$ に送信します。
:::

@def:cat-category の不整合状態には小さな点が隠されています。 $\mathsf{Set}$ では、$\mathbb{Z}$ から $\mathbb{Z}$ までの関数 $x \mapsto x^2$ と、$\mathbb{Z}$ から $\mathbb{N}$ までの関数 $x \mapsto x^2$ は同じ値になります。ターゲットが異なるため、これらは異なる射です。したがって、$\mathsf{Set}$ の射は、そのターゲットとともに関数になります。 F1 はすでに関数のターゲット部分を作成しているため、実際には何も変わりません。

::: pitfall pit:cat-same-underlying (同じマップは 2 つの射になる可能性があります)
射はそのソースとターゲットを持ち、構造を持つ集合の範疇では構造も持ちます。 $\mathbb{R}$ の恒等関数は、通常のトポロジーの $\mathbb{R}$ から非離散トポロジーの $\mathbb{R}$ までの $\mathsf{Top}$ の射です。これは恒等射 $1_{\mathbb{R}}$ とは異なる射であり、恒等関数 back が連続でないため、$\mathsf{Top}$ には逆射がありません。
:::

オブジェクトの同一性は公理によって固定されるため、項目 4 のデータは実際の選択ではありません。

::: proposition prop:cat-identity-unique (アイデンティティはユニークです)
$X$ をカテゴリのオブジェクトとします。 $e \colon X \to X$ と $e' \colon X \to X$ が両方とも恒等法を満たす場合、$e = e'$ になります。
:::

::: proof
$e' \circ e = e$ ($e'$ はアイデンティティであるため)、および $e' \circ e = e'$ ($e$ はアイデンティティであるため) の 2 つを構成します。ということで$e = e'$。
:::

::: lean prop:cat-identity-unique
:::

これはグループが 1 つの単位であることを証明するもので、矢印のみを使用します。これは、あらゆる圏に一度に当てはまる、本書の最初の証明です。

## 機械による公理のチェック

有限カテゴリはテーブルで指定できます。オブジェクト $0, \dots, n - 1$ と射 $0, \dots, m - 1$ に番号を付けます。ソース、ターゲット、およびアイデンティティをリストとして保存し、構成を両端が一致しない空のエントリを持つ $m \times m$ テーブルとして保存します。パッケージ `fincat` は、この方法でカテゴリを保存し、すべてのケースを試して公理をチェックします。

::: algorithm alg:cat-check (有限圏の公理を確認する)
1. 各ソースとターゲットがオブジェクトであること、および $x$ の ID が $x$ から $x$ になることを確認します。
2. 射の各ペア $(g, f)$ について
3. | $f$ のターゲットが $g$ のソースである場合に、$g \circ f$ が正確に定義されていることを確認してください
4. |定義されている場合は、$g \circ f$ が $f$ のソースから $g$ のターゲットに移動することを確認します。
5. 各射 $f \colon x \to y$ について、$1_y \circ f = f$ と $f \circ 1_x = f$ をチェックします。
6. コンポーザブル トリプル $(h, g, f)$ ごとに、$h \circ (g \circ f) = (h \circ g) \circ f$ を確認します。
:::

::: lean alg:cat-check
:::

```go file=examples/F6/fincat/fincat.go region=check
for _, f := range append(append([]int{}, c.Src...), c.Tgt...) {
    if f < 0 || f >= c.Objects {
        return errors.New("fincat: a morphism has no object as its source or target")
    }
}
for x, i := range c.Id { // the identity of x goes from x to x
    if c.Src[i] != x || c.Tgt[i] != x {
        return fmt.Errorf("fincat: the identity of %d does not go from %d to %d", x, x, x)
    }
}
for g := 0; g < m; g++ { // composites exist exactly for matching ends
    for f := 0; f < m; f++ {
        h := c.Comp[g][f]
        if c.Tgt[f] != c.Src[g] {
            if h != None {
                return fmt.Errorf("fincat: %s ∘ %s is defined, but the ends do not match", c.Name(g), c.Name(f))
            }
            continue
        }
        if h < 0 || h >= m || c.Src[h] != c.Src[f] || c.Tgt[h] != c.Tgt[g] {
            return fmt.Errorf("fincat: %s ∘ %s has the wrong source or target", c.Name(g), c.Name(f))
        }
    }
}
for f := 0; f < m; f++ { // identity laws
    if c.Comp[c.Id[c.Tgt[f]]][f] != f || c.Comp[f][c.Id[c.Src[f]]] != f {
        return fmt.Errorf("fincat: an identity law fails at %s", c.Name(f))
    }
}
for h := 0; h < m; h++ { // associativity: h ∘ (g ∘ f) = (h ∘ g) ∘ f
    for g := 0; g < m; g++ {
        if c.Tgt[g] != c.Src[h] {
            continue
        }
        for f := 0; f < m; f++ {
            if c.Tgt[f] != c.Src[g] {
                continue
            }
            if c.Comp[h][c.Comp[g][f]] != c.Comp[c.Comp[h][g]][f] {
                return fmt.Errorf("fincat: associativity fails at %s, %s, %s", c.Name(h), c.Name(g), c.Name(f))
            }
        }
    }
}
```

$m$ 射では、最後のステップで最大 $m^3$ テストが行われます。これは、次のセクションの小さなカテゴリでは高速です。プログラムは最初の失敗を報告します。テスト `TestNotACategory` では、2 つの壊れたテーブルが与えられます。最初のリレーションでは、$0 \le 1 \le 2$ に $0 \le 2$ がないため、コンポジットが欠落しています。 2 番目の $1_1 \circ u$ は $v$ に設定され、チェックでは $u$ でアイデンティティ則が失敗したことが報告されます。

::: check chk:cat-definition
1. $\mathsf{Grp}$ では、$\mathbb{Z}/3$ の恒等射は何ですか?また、なぜ準同型射なのでしょうか?
2. 三角形の 3 番目の辺には、$f \colon X \to Y$、$g \colon Y \to X$、および $1_X$ があります。いつ通勤しますか？
3. $\mathbb{R}$ から $\{0\}$ への定数マップと、値 $0$ を持つ $\mathbb{R}$ から $\{0, 1\}$ への定数マップ: それらは $\mathsf{Set}$ の同じ射ですか?
:::
