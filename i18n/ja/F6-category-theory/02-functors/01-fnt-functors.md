---
title: ファンクター
---

群の準同型は積と単位を尊重します。関手は、同じアイデアを 1 レベル上にしたもので、構成と同一性を尊重する圏のマップです。

## 定義

::: definition def:fnt-functor (ファンクター)
$\mathcal{C}$ と $\mathcal{D}$ をカテゴリとします。 **関数** $F \colon \mathcal{C} \to \mathcal{D}$ が代入する

1. $\mathcal{C}$ の各オブジェクト $X$、$\mathcal{D}$ のオブジェクト $F(X)$、および
2. $\mathcal{C}$ の各射 $f \colon X \to Y$ へ $\mathcal{D}$ の射 $F(f) \colon F(X) \to F(Y)$、

$g \circ f$ が定義されている場合は常に、各オブジェクト $X$ の $F(1_X) = 1_{F(X)}$、および $F(g \circ f) = F(g) \circ F(f)$ のようになります。
:::

::: lean def:fnt-functor
:::

$F(X)$ および $F(f)$ の場合は、$FX$ および $Ff$ と書くことがよくあります。 2 つの法則は、$F$ が $\mathcal{C}$ の各可換図を $\mathcal{D}$ の可換図に送信することを示しています。三角形 $h = g \circ f$ は三角形 $F(h) = F(g) \circ F(f)$ になります。

関手は常に 2 つ存在します。恒等関手 $1_{\mathcal{C}}$ は、各オブジェクトと各射をそれ自体に送信します。 $\mathcal{D}$ のオブジェクト $D$ の場合、値 $D$ を持つ定数関手は、各オブジェクトを $D$ に送信し、各射を $1_D$ に送信します。 2 つの関手 $F \colon \mathcal{C} \to \mathcal{D}$ および $G \colon \mathcal{D} \to \mathcal{E}$ には、$(G \circ F)(X) = G(F(X))$ および $(G \circ F)(f) = G(F(f))$ を含む複合 $G \circ F$ があります。 $G(F(g \circ f)) = G(F(g) \circ F(f)) = G(F(g)) \circ G(F(f))$ 以降は関手であり、同一性についても同じことが当てはまります。

## 忘れっぽい自由関手

::: example ex:fnt-forgetful (忘れっぽい関手)
**忘却関手** は、オブジェクトの構造の一部を保持し、残りの部分を忘れます。

1. $U \colon \mathsf{Grp} \to \mathsf{Set}$ は、グループをその要素のセットに送信し、準同型をそのマップに送信します。恒等は恒等マップに進み、準同型写像の合成はそれらのマップの合成です。
2. $\mathsf{Ring} \to \mathsf{Ab}$ はリング $R$ をアーベル グループ $(R, +)$ に送信し、積を忘れます。環準同型は和を尊重するため、加法群の準同型です。
3. $\mathsf{Top} \to \mathsf{Set}$ はトポロジを忘れ、$\mathsf{Vect}_K \to \mathsf{Ab}$ はスカラーを忘れます。
4. $\mathsf{Ab} \to \mathsf{Grp}$ は積が可換であることを忘れています。この関手は、サブ圏を含める場合と同様に、各オブジェクトと射をそれ自体に送信します。
:::

もう一方の方向は、構造を構築する必要があるため、より困難です。 **フリー 関手** は、セット上にフリー オブジェクトを構築します。

::: example ex:fnt-free (フリーファンクター)
1. 自由グループは関手 $F \colon \mathsf{Set} \to \mathsf{Grp}$ を与えます。集合 $S$ は、$S$ の縮小単語のグループ $F(S)$ に移動します (A3、第 11 章)。写像 $f \colon S \to T$ は、各文字 $s$ を $f(s)$ に置き換えて縮小する準同型 $F(f) \colon F(S) \to F(T)$ に進みます。普遍的性質により、$F(f)$ は文字上で $f$ と一致する 1 つの準同型です。この一意性から関手の法則が導き出されます。$F(g) \circ F(f)$ と $F(g \circ f)$ は両方とも、文字に関して $g \circ f$ と一致します。
2. 自由ベクトル空間は $\mathsf{Set} \to \mathsf{Vect}_K$ を与えます。集合 $S$ は、基底 $e_s$、$s \in S$ を持つ、有限集合の外側でゼロである関数 $S \to K$ の空間 $K^{(S)}$ に移動します。マップ $f$ は、$e_s \mapsto e_{f(s)}$ の線形マップに移動します。
3. 同様に、自由アーベル群 $\mathbb{Z}^{(S)}$ は $\mathsf{Set} \to \mathsf{Ab}$ を与えます。
:::

@fig:cat-opening のパネル (a) の自由グループには 2 種類の矢印、集合の写像と準同型写像がありました。関手 $F$ と $U$ は 2 つの種類を接続します。第 6 章では、これらが随伴関手のペアであることを示します。

## 以前の本の関手

::: example ex:fnt-functors (より多くのファンクター)
1. *アーベル化。* グループ $G$ を、その最大のアーベル商 (A3、@prop:hom-abelianization) である $G/G'$ に送信します。準同型 $f \colon G \to H$ は整流子を整流子に送信するため、$f(G') \subseteq H'$、$f$ は $\bar f \colon G/G' \to H/H'$、$gG' \mapsto f(g)H'$ を誘導します。 $\bar f$ は代表者に基づいて計算されるため、法則が成り立ちます。これは関手 $\mathsf{Grp} \to \mathsf{Ab}$ です。
2. *パスコンポーネント* スペース $X$ をそのパスコンポーネント (G1、@def:tcon-path-component) のセット $\pi_0(X)$ に送信します。連続マップ $f \colon X \to Y$ は、$x$ から $x'$ へのパスを $f(x)$ から $f(x')$ へのパスに送信します。したがって、各パス コンポーネントを 1 つのパス コンポーネントに送信し、マップ $\pi_0(f) \colon \pi_0(X) \to \pi_0(Y)$ を与えます。これは関手 $\pi_0 \colon \mathsf{Top} \to \mathsf{Set}$ です。
3. *パワー セット。* セット $X$ をそのパワー セット $\mathcal{P}(X)$ に送信し、マップ $f \colon X \to Y$ をダイレクト イメージ $\mathcal{P}(f) \colon S \mapsto f(S)$ に送信します。次に$\mathcal{P}(g \circ f)(S) = g(f(S))$と$\mathcal{P}(1_X)(S) = S$。これは共変累乗集合関手 $\mathsf{Set} \to \mathsf{Set}$ です。
4. *モノイドとプレオーダー。* $M$ と $N$ をモノイドとします。関手 $\mathsf{B}M \to \mathsf{B}N$ は、1 つのオブジェクトを 1 つのオブジェクトに送信し、$M$ の要素である射を $N$ の要素に送信します。法律では$F(1) = 1$と$F(ab) = F(a) F(b)$と書かれています。したがって、関手 $\mathsf{B}M \to \mathsf{B}N$ はモノイド準同型です。同様に、2 つの予約注文のカテゴリ間の関手は、@fig:fnt-functor のような単調マップです。$x \le y$ の場合、矢印 $x \to y$ があるため、矢印 $F(x) \to F(y)$ が存在します。
:::

## 関手が保持するもの

関手は、複合体間のすべての方程式を保持します。このような方程式によって定義される第 1 章の各概念も保持されます。

::: proposition prop:fnt-preserves-iso (ファンクターは同型性を保存します)
$F \colon \mathcal{C} \to \mathcal{D}$ を関数とします。 $f \colon X \to Y$ が $\mathcal{C}$ の同型である場合、$F(f)$ は $\mathcal{D}$ および $F(f)^{-1} = F(f^{-1})$ の同型です。したがって、$X \cong Y$ は $F(X) \cong F(Y)$ を意味します。
:::

::: proof
$F(f^{-1}) \circ F(f) = F(f^{-1} \circ f) = F(1_X) = 1_{F(X)}$、同様に$F(f) \circ F(f^{-1}) = 1_{F(Y)}$。
:::

::: lean prop:fnt-preserves-iso
:::

この命題は、2 つのオブジェクトが同型ではないことを簡単にテストするものです。空間 $\mathbb{R}$ および $\mathbb{R} \setminus \{0\}$ は、$\pi_0$ が $1$ および $2$ 要素を持つセットに送信するため、同相同相ではありません。グループ $S_3$ と $\mathbb{Z}/6$ は、アーベル化によって $\mathbb{Z}/2$ と $\mathbb{Z}/6$ に送信されるため、同型ではありません。この章の最後にある Lean の演習では、Mathlib での命題を証明します。

同じ証明は、関手が分割された単型性と分割された準同型を保持することを示しています。すべての単型性を維持するわけではありません。カテゴリ $\mathsf{2}$ では、予約注文のすべての矢印と同様に、矢印 $u \colon 0 \to 1$ は単型です。 $F \colon \mathsf{2} \to \mathsf{Set}$ が $0$ を $\{a, b\}$ に、$1$ を $\{c\}$ に、そして $u$ を定数マップに送信します。これは関手であり、$F(u)$ は単射ではないため、$\mathsf{Set}$ の単型ではありません。

## 関手のチェック

有限のカテゴリにとって、法則は有限のテストです。パッケージ `functors` は、関手を 2 つのリスト (各オブジェクトのイメージと各射のイメージ) として `fincat` のテーブルの数値として保存します。

::: algorithm alg:fnt-check (有限カテゴリのマップはファンクターですか?)
1. $\mathcal{C}$ の各射 $f \colon x \to y$ について
2. | $F(f)$ が $F(x)$ から $F(y)$ に移行しない場合は、「no」を返します。
3. $\mathcal{C}$ の各オブジェクト $x$
4. | $F(1_x) \neq 1_{F(x)}$の場合、「いいえ」を返します
5. $g \circ f$ が定義された各ペア $g, f$
6. | $F(g \circ f) \neq F(g) \circ F(f)$の場合、「いいえ」を返します
7. 「関数」を返す
:::

::: lean alg:fnt-check
:::

```go file=examples/F6/functors/functors.go region=fcheck
for f := range C.Src {
    if D.Src[F.Mor[f]] != F.Ob[C.Src[f]] || D.Tgt[F.Mor[f]] != F.Ob[C.Tgt[f]] {
        return fmt.Errorf("F(%s) does not go from F(source) to F(target)", C.Name(f))
    }
}
for x := 0; x < C.Objects; x++ {
    if F.Mor[C.Id[x]] != D.Id[F.Ob[x]] {
        return fmt.Errorf("F does not send the identity of %d to an identity", x)
    }
}
for g := range C.Src {
    for f := range C.Src {
        if gf := C.Comp[g][f]; gf != fincat.None && F.Mor[gf] != D.Comp[F.Mor[g]][F.Mor[f]] {
            return fmt.Errorf("F(%s ∘ %s) is not F(%s) ∘ F(%s)", C.Name(g), C.Name(f), C.Name(g), C.Name(f))
        }
    }
}
```

テスト `TestMonotoneMapIsAFunctor` は、@fig:fnt-functor の関手を構築し、それをチェックします。テスト `TestBrokenFunctor` は、並列ペアをそれ自体にマップし、オブジェクト $1$ の ID を $0$ の ID に送信し、チェックが失敗することを確認します。その射は、$F(1)$ から $F(1)$ にはなりません。 $m$ 射を含むカテゴリの場合、チェックは約 $m^2$ ステップで行われます。

::: check chk:fnt-functors
1. アーベル化関手は、その符号に順列を送る準同型 $S_3 \to \{\pm 1\}$ に対して何をしますか?
2. $F \colon \mathsf{B}(\mathbb{Z}, +) \to \mathsf{B}(\mathbb{Z}, +)$ が $n$ を $3n$ に送信します。 $F$ は関手ですか? $n \mapsto n + 1$ってやつですか？
3. $\pi_0$ を使用して、円と 8 の字が 2 つの互いに素な円の空間と同相ではないことを示します。
:::
