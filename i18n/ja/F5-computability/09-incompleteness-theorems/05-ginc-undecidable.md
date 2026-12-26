---
title: 決定不可能な理論
---

@thm:ginc-undecidable は、$\mathsf{Q}$ を含む理論についてです。このセクションでは、$\mathsf{Q}$ と単に一致する理論、および整数と有理数への解釈を通じて、さらに決定不可能性を伝えます。

::: definition def:ginc-essentially-undecidable (Undecidable theory) {lean="none: Mathlib has no proof system for first order logic"}
理論 $T$ は、その定理のセットが決定不可能な場合、**決定不可能**となります。同じ言語内のすべての一貫した理論 $T' \supseteq T$ が決定不可能である場合、一貫した理論 $T$ は**本質的に決定不可能**です。
:::

::: proposition prop:ginc-q-essentially ($\mathsf{Q}$ is essentially undecidable) {lean="none: Mathlib has no proof system for first order logic"}
$\mathsf{Q}$ は本質的に決定不可能です。さらに、$T \cup \mathsf{Q}$ が矛盾しないような $\mathcal{L}_A$ 内の $T$ 理論はすべて決定できません。特に、$\mathcal{L}_A$ の有効な文のセットは決定できません。
:::

::: proof
最初のクレームは @thm:ginc-undecidable のパート 1 です。 2 番目の場合、$\bigwedge \mathsf{Q}$ を $\mathsf{Q}$ の 8 つの公理の積とします。次に、$T \vdash \bigwedge \mathsf{Q} \to \sigma$ のときにちょうど $T \cup \mathsf{Q} \vdash \sigma$ になります。 $T$ が決定可能であれば、一貫性があり、$\mathsf{Q}$ を含む $T \cup \mathsf{Q}$ も決定可能です。最後の主張として、$T = \emptyset$ を取り上げます。
:::

最後の主張は、言語 $\mathcal{L}_A$ のチャーチの定理 (@thm:rice-church) です。第 7 章ではチューリング マシンの実行から証明しましたが、ここでは @cor:inc-church のように算術から得ています。証明には $\mathsf{Q}$ が有限である必要があります。 $\mathsf{PA}$ と一致する理論は $\mathsf{Q}$ と一致するため、$\mathsf{PA}$ も同様にカバーします。

## 解釈

構造 $\mathfrak{A}$ (@def:dfn-interpretation) 内の $\mathfrak{N}$ の解釈は、$\mathcal{L}_A$ の各文 $\sigma$ を $\mathfrak{A}$ に関する文 $\sigma^*$ に翻訳し、その翻訳は計算可能です。 @prop:dfn-interpretation-transfer は、$\mathfrak{A} \models \sigma^*$ のときに $\mathfrak{N} \models \sigma$ と正確に言います。

::: proposition prop:ginc-interpretation (Interpretations carry undecidability) {lean="none: Mathlib has no proof system for first order logic and no interpretations of one theory in another"}
$\mathfrak{N}$ を $\mathfrak{A}$ で解釈できるようにします。その場合、$T$ と $\mathfrak{A} \models T$ のすべての理論は決定不可能です。特に$\operatorname{Th}(\mathfrak{A})$は決められません。
:::

::: proof
$\chi$ を $\mathsf{Q}$ の 8 つの公理の変換の積とします。解釈の公式が領域、他の公式を尊重する同値関係、および関数を定義するという文を追加します。 $C$ を $\sigma$ と $T \vdash \chi \to \sigma^*$ のセットとします。 $\mathsf{Q} \vdash \sigma$ の場合、$T$ および $\chi$ の各モデル $\mathfrak{M}$ は、$\sigma$ を満たす $\mathsf{Q}$ のモデルを解釈するため、$\mathfrak{M} \models \sigma^*$ になります。したがって、$\sigma \in C$。 $\mathsf{Q} \vdash \neg \sigma$の場合は$\mathfrak{N} \models \neg \sigma$なので$\mathfrak{A} \models \chi \wedge \neg \sigma^*$、$\mathfrak{A} \models T$なので$\sigma \notin C$となります。 $T$ が決定可能であれば、@thm:ginc-undecidable に対して $C$ が決定可能になります。
:::

ラグランジュの四平方定理により、自然数は整数 $a^2 + b^2 + c^2 + e^2$ となります。したがって、式 $\exists a \, \exists b \, \exists c \, \exists e \, (x = a \cdot a + b \cdot b + c \cdot c + e \cdot e)$ は、$(\mathbb{Z}, +, \cdot)$ の $\mathbb{N}$ を定義します。解釈には、パラメーターなしの $0$、$S$、および $<$ (@def:dfn-interpretation) も必要です。ここで、$0$ は $x + x = x$ を備えた $x$、$1$ はユニット、$S(x) = x + 1$、$x < y$ は $\exists a \, \exists b \, \exists c \, \exists e \, (y = x + 1 + a \cdot a + b \cdot b + c \cdot c + e \cdot e)$ を表します。この命題は次のことを与える。

- $\operatorname{Th}(\mathbb{Z}, +, \cdot)$ は決定できません。
- 可換環の理論は、$\mathbb{Z}$ がそのモデルであるため決定不可能です。

::: proposition prop:ginc-robinson-q (J. Robinson, stated) {lean="none: the book states this result without a proof"}
セット $\mathbb{Z}$ はフィールド $(\mathbb{Q}, +, \cdot)$ で定義できます。したがって、$\operatorname{Th}(\mathbb{Q}, +, \cdot)$ と場の理論は決定不可能 [@robinson1949] です。
:::

ロビンソンの公式では、$\mathbb{Q}$ 上の 2 次形式の算術演算が使用されていますが、この章ではそれを証明しません。 @fig:ginc-interpretations はこのセクションの理論をまとめています。

::: figure fig:ginc-interpretations {fig=f5-ginc-interpretations width=1.0}
決定不可能な理論と決定可能な理論。 $\mathfrak{B}$ から $\mathfrak{A}$ への矢印は、$\mathfrak{B}$ が $\mathfrak{A}$ で解釈可能であり、決定不能性がそれに沿って移動することを意味します。ロビンソンの公式によれば、$\mathfrak{N}$ は 4 マス分 $\mathbb{Z}$ に収まり、$\mathbb{Z}$ は $\mathbb{Q}$ に収まります。プレスバーガー算術 $\mathsf{Pr}$ と実体は決定可能です。
:::

もう一方の側には、決定可能な $(\mathbb{N}, 0, S, +, <)$ の言語 (@thm:pa-presburger-complete) で書かれたプレスバーガー算術 $\mathsf{Pr}$ と、タルスキが数量詞消去 [@tarski1951] によって決定した $(\mathbb{R}, +, \cdot)$ の理論が立っています。 $\mathbb{N}$(@prop:pa-mul-not-definable)では加算から乗算を定義できず、$\mathbb{R}$では整数を定義できません。つまり、算術を決定不可能にするのは、整数における $+$ と $\cdot$ の組み合わせです。 @thm:ginc-undecidable の証明は、@prop:ginc-graph での $\mathsf{Pr}$ に対して失敗します。$\beta$ 関数には乗算が必要です。

::: check chk:ginc-undecidable
1. $\mathcal{L}_A$ の空の理論は本質的に決定不可能ですか?
2. $\mathsf{Q}$ を含む $\mathcal{L}_A$ の決定可能な理論の名前を付けるか、理論が存在しない理由を述べてください。
3. $\mathbb{Z}$ の $\mathfrak{N}$ の解釈に乗算が必要なのはなぜですか?
:::
