---
title: 基準
---

定義をチェックするには、逆同値 $G$ と両方の自然同型を構築する必要があります。このセクションでは、$F$ の 2 つのプロパティで十分であることを示します。次に、$G$、$\eta$、$\varepsilon$ が選択肢から生まれます。

## 同型までのあらゆるオブジェクトに到達

::: definition def:eqv-essentially-surjective (本質的な主観性)
関手 $F \colon \mathcal{C} \to \mathcal{D}$ は、$\mathcal{D}$ の各オブジェクト $Y$ が、$\mathcal{C}$ のオブジェクト $X$ について $F(X)$ と同型である場合、**本質的に全射的**です。
:::

::: lean def:eqv-essentially-surjective
:::

オブジェクトに対して全射的である関手はこの特性を持ち、オブジェクトに対して全射的ではない $M \colon \mathrm{Mat}_K \to \mathsf{FinVect}_K$ も同様です。各 $V$ は $K^{\dim V}$ と同型です。 $\mathsf{FinSet}$ の完全なサブカテゴリをセット $\{0, \dots, n - 1\}$ に含めることにも特性があります。 $S_3$ と同型のアーベル群がないため、$\mathsf{Grp}$ に $\mathsf{Ab}$ を含めることはできません。

完全に忠実な関手は同型も反映します。

::: lemma lem:eqv-reflect (完全に忠実なファンクターは同型性を反映します)
$F$ を完全に忠実なものとし、$f \colon X \to X'$ を $F(f)$ が同型写像となるような射とします。したがって、$f$ は同型写像です。したがって、$F(X) \cong F(X')$ は $X \cong X'$ を意味します。
:::

::: proof
$F$ がいっぱいなので、一部の $g \colon X' \to X$ は $F(f)^{-1} = F(g)$ になります。次に、$F(g \circ f) = 1_{F(X)} = F(1_X)$、$F$ が忠実なので、$g \circ f = 1_X$ になります。同じく$f \circ g = 1_{X'}$。 2 番目のクレームでは、$F$ が完全であるため、同型 $F(X) \to F(X')$ は、一部の $f$ に対して $F(f)$ になります。
:::

::: lean lem:eqv-reflect
:::

## 基準

::: theorem thm:eqv-criterion (同等性の基準)
関手 $F \colon \mathcal{C} \to \mathcal{D}$ は、完全に忠実で本質的に全射的である場合、圏の同値の一部となります。
:::

::: proof
まず、$(F, G, \eta, \varepsilon)$ を等価性とします。各 $Y$ は $\varepsilon_Y$ によって $F(G(Y))$ と同型であるため、$F$ は @def:eqv-essentially-surjective のプロパティを持ちます。 $f, f' \colon X \to X'$を$F(f) = F(f')$にしましょう。 $\eta$ の自然性により $f = \eta_{X'}^{-1} \circ G(F(f)) \circ \eta_X$ が得られ、同じ式が $f'$ にも与えられます。したがって、$f = f'$、$F$ は忠実です。 @prop:eqv-inverseの対称性により、$G$も忠実です。次に、$g \colon F(X) \to F(X')$、そして $f = \eta_{X'}^{-1} \circ G(g) \circ \eta_X$ にします。自然は$G(F(f)) = \eta_{X'} \circ f \circ \eta_X^{-1} = G(g)$を与えます。 $G$は忠実なので、$F(f) = g$なので、$F$がいっぱいです。

逆に、$F$ を完全に忠実にし、$\mathcal{D}$ の各オブジェクトをいくつかの $F(X)$ と同型とします。 $\mathcal{D}$ のオブジェクト $Y$ ごとに、$\mathcal{C}$ のオブジェクト $G(Y)$ と同型写像 $\varepsilon_Y \colon F(G(Y)) \to Y$ を選択します。 $g \colon Y \to Y'$ の場合、射 $\varepsilon_{Y'}^{-1} \circ g \circ \varepsilon_Y \colon F(G(Y)) \to F(G(Y'))$ は、正確に 1 つの $h \colon G(Y) \to G(Y')$ に対して $F(h)$ となり、$G(g) = h$ とします。 @fig:eqv-criterionです。それから
$$ F(G(g') \circ G(g)) = \varepsilon_{Y''}^{-1} \circ g' \circ \varepsilon_{Y'} \circ \varepsilon_{Y'}^{-1} \circ g \circ \varepsilon_Y = F(G(g' \circ g)) , $$
そして$F(G(1_Y)) = 1 = F(1_{G(Y)})$。 $F$ は忠実であるため、$G$ は関手です。構造的には $\varepsilon_{Y'} \circ F(G(g)) = g \circ \varepsilon_Y$ なので、$\varepsilon \colon F \circ G \Rightarrow 1_{\mathcal{D}}$ は自然な同型写像です。

$\mathcal{C}$ の $X$ の場合、$\eta_X \colon X \to G(F(X))$ を $F(\eta_X) = \varepsilon_{F(X)}^{-1}$ との 1 つの射とします。 @lem:eqv-reflectによる同型写像です。 $f \colon X \to X'$ の場合、$F(f)$ での $\varepsilon$ の自然性は次のようになります。
$$ F(G(F(f)) \circ \eta_X) = F(G(F(f))) \circ \varepsilon_{F(X)}^{-1} = \varepsilon_{F(X')}^{-1} \circ F(f) = F(\eta_{X'} \circ f) . $$
$F$は忠実なので、$G(F(f)) \circ \eta_X = \eta_{X'} \circ f$、$\eta$は自然です。
:::

::: lean thm:eqv-criterion
:::

::: figure fig:eqv-criterion {fig=f6-eqv-criterion width=0.7}
基準が射 $g \colon Y \to Y'$ で $G$ をどのように定義するか。アクセントカラーの同型 $\varepsilon_Y$ および $\varepsilon_{Y'}$ が選択されます。上の矢印 $\varepsilon_{Y'}^{-1} \circ g \circ \varepsilon_Y$ は、ちょうど 1 つの $h$ の $F(h)$ であり、$G(g)$ はその $h$ です。プログラムは、@fig:eqv-equivalence のグループイドに $\mathsf{B}S_2$ を含めて、この方法で $G$ を構築し、各 $h$ が存在すること、一意であること、および $G$ が関手であることを確認します。
:::

## 選択

証明では、$\mathcal{D}$ のすべてのオブジェクト $Y$ に対して、オブジェクト $G(Y)$ と同型写像 $\varepsilon_Y$ が選択されます。小さなカテゴリの場合、これは空でない集合の族に選択される公理です。 $\mathsf{FinVect}_K$ などの大きなものの場合、@thm:eqv-mat-vect の証明の後に説明されているように、本書ではこれが許可されているクラスを選択することになります。選択が異なると異なる関手 $G$ が得られ、@exr:eqv-unique-inverse は、そのうちの 2 つが自然に同型であることを示しています。したがって、逆等価性は自然同型まで一意であり、定義で要求できるのはこれだけです。

この定理はまた、線形マップの行列は、その選択までは標準的な概念であるとも述べています。関手 $M$ は @prop:fnt-mat-vect によって完全に忠実であり、各空間 $V$ は $K^{\dim V}$ と同型であるため、@thm:eqv-criterion は、選択された基底から構築された $G$ を使用して、再び @thm:eqv-mat-vect を与えます。

## 基準のテスト

有限カテゴリ間の関手の場合、両方のプロパティは有限テストです。完全かつ忠実であるかどうかは、第 2 章のテストです。2 番目のプロパティについては、$\mathcal{D}$ の各オブジェクト $y$ には、オブジェクト $x$ と同型 $F(x) \to y$ が必要です。

::: algorithm alg:eqv-check (ファンクターは等価ですか?)
1. 第 2 章のように、$F$ が忠実で完全であるかどうかをテストします。
2. $\mathcal{D}$ の各オブジェクト $y$
3. | $\mathcal{C}$ のオブジェクト $x$ を検索して、逆行列を持つ射 $F(x) \to y$ を探します。
4. |何もない場合、$F$ は等価ではありません
5. $F$ は、完全に忠実であり、すべての $y$ の検索が成功した場合に等価です。
:::

::: lean alg:eqv-check
:::

```go file=examples/F6/equiv/equiv.go region=check
faithful, full := functors.FullFaithful(F)
fullyFaithful = faithful && full
essSurj = true
for y := 0; y < F.D.Objects; y++ {
    hit := false
    for x := 0; x < F.C.Objects && !hit; x++ {
        for _, f := range F.D.Hom(F.Ob[x], y) {
            if _, ok := F.D.Inverse(f); ok {
                hit = true // F(x) ≅ y
                break
            }
        }
    }
    if !hit {
        essSurj = false
    }
}
```

テスト `TestTwoIsNotEquivalentToOne` は、関手を $\mathsf{2}$ から $\mathsf{1}$ に取得します。すべてのオブジェクトに到達しますが、完全ではありません。$\mathsf{2}$ の $1$ から $0$ までのホムセットは空ですが、そのイメージのホムセットはアイデンティティを持っています。したがって、$\mathsf{2}$ と $\mathsf{1}$ はこの関手によって等価ではなく、@exr:eqv-two-one はどの関手も機能しないことを示しています。

::: check chk:eqv-criterion
1. 各セットはグループの基礎となるセットと同型ですか?各群は自由群と同型ですか?答えは、忘れっぽい関手 $\mathsf{Grp} \to \mathsf{Set}$ と自由群関手について何を示していますか?
2. 有限アーベル群に $\mathsf{Ab}$ の完全なサブカテゴリを含めることは、$\mathsf{Ab}$ と同等ですか?
3. $F \colon \mathcal{C} \to \mathcal{D}$ を完全に忠実なものとし、$\mathcal{D}'$ を一部の $F(X)$ と同型のオブジェクト上の $\mathcal{D}$ の完全なサブカテゴリとする。 $F$ が同等の $\mathcal{C} \simeq \mathcal{D}'$ を与えることを示します。
:::
