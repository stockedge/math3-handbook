---
title: 不完全性定理
---

このセクションの $T$ は、2 つのプロパティを持つ $\mathcal{L}_A$ の理論です。まず、$T$ には $\mathsf{Q}$ が含まれます。$\mathsf{Q}$ の各公理は $T$ の定理です。第二に、$T$ の公理のセットは決定可能です。 $\mathsf{Q}$ と $\mathsf{PA}$ の両方にこれらのプロパティがあります。 @prop:inc-derivation-check と @prop:inc-representability のパート 2 により、ある式は $\mathsf{Q}$ における $T$ からの導出を表します。

::: definition def:inc-provability-predicate (確率述語、$\omega$-consistency)
1. $\mathrm{Prf}_T(x, y)$ を、$T$ のすべての未解決の仮定を使用して、$n$ がゲーデル数 $m$ で文の導出をコード化するようなペア $(n, m)$ の集合を $\mathsf{Q}$ で表す式とします。 $T$ の **証明述語** は、式 $\mathrm{Prov}_T(y) = \exists x \, \mathrm{Prf}_T(x, y)$ です。
2. $T$ 理論は、各 $n \in \mathbb{N}$ に対して $T \vdash \exists x \, \varphi(x)$ と $T \vdash \neg \varphi(\bar{n})$ のような式 $\varphi(x)$ がない場合、*$\omega$ 一貫性* となります。
:::

各文 $\sigma$、$T \vdash \sigma$ は、$T$ からの $\sigma$ の派生が存在する場合に限り、$\mathfrak{N} \models \mathrm{Prov}_T[\ulcorner \sigma \urcorner]$ の場合に限り同様です。 $T$ 理論自体は、これの一部を示しています。

- $T \vdash \sigma$ の場合、$\mathsf{Q} \vdash \mathrm{Prov}_T(\overline{\ulcorner \sigma \urcorner})$: $n$ を $\sigma$ の派生コードとし、$\mathsf{Q} \vdash \mathrm{Prf}_T(\bar{n}, \overline{\ulcorner \sigma \urcorner})$ とし、${\exists}\mathrm{I}$ を適用します。
- $T \nvdash \sigma$ の場合、$n$ は $\sigma$ の派生をコード化しないため、各 $n \in \mathbb{N}$ に対して $\mathsf{Q} \vdash \neg \mathrm{Prf}_T(\bar{n}, \overline{\ulcorner \sigma \urcorner})$ になります。

2 番目の項目には $\mathsf{Q} \vdash \neg \mathrm{Prov}_T(\overline{\ulcorner \sigma \urcorner})$ は与えられません。 $n$ ごとに 1 つの証明が与えられ、$\omega$ の整合性は、$T$ が反対の存在文を証明できないようにする条件です。 $\omega$ が矛盾しない理論は一貫しています。矛盾する理論は $\exists x \, (x = x)$ とそれぞれの $\neg (\bar{n} = \bar{n})$ を証明します。 $\mathfrak{N}$ で公理が真である各理論は、健全性によって $\omega$ に一貫性があります。つまり、$T \vdash \exists x \, \varphi(x)$ の場合、一部の $n$ については $\mathfrak{N} \models \varphi[n]$、次に $T \nvdash \neg \varphi(\bar{n})$ になります。

## 最初の定理

対角補題を式 $\neg \mathrm{Prov}_T(y)$ に適用すると、文 $G_T$ が得られます。
$$ \mathsf{Q} \vdash G_T \leftrightarrow \neg \mathrm{Prov}_T(\overline{\ulcorner G_T \urcorner}) . $$
$G_T$ という文は、「$T$ では証明できない」と述べています。真実の代わりに証明性を付けた@sec:inc-tarskiの嘘つきの文章です。真実は定義できないので、嘘つきの議論は矛盾を引き起こしました。確率は定義可能であるため、同じ議論によって $T$ が決定しない文が得られます。

::: theorem thm:inc-first (ゲーデルの第一不完全性定理)
$T$ を、$\mathsf{Q}$ を含み、決定可能な一連の公理を持つ $\mathcal{L}_A$ 内の理論とする。

1. $T$ が一貫している場合は、$T \nvdash G_T$、および $\mathfrak{N} \models G_T$。
2. $T$ が $\omega$ に整合性がある場合は、$T \nvdash \neg G_T$。

したがって、この種の $\omega$ に一貫した理論は完全ではありません。
:::

::: proof
$T$ には $\mathsf{Q}$、$T \vdash G_T \leftrightarrow \neg \mathrm{Prov}_T(\overline{\ulcorner G_T \urcorner})$ が含まれます。

1. $T \vdash G_T$ と仮定します。上記の最初の項目 $\mathsf{Q} \vdash \mathrm{Prov}_T(\overline{\ulcorner G_T \urcorner})$ により、$T$ がそれを証明します。 $T \vdash G_T$ と二条件付き $T \vdash \neg \mathrm{Prov}_T(\overline{\ulcorner G_T \urcorner})$ から。したがって、$T$ は矛盾しています。ここで、$T$ に一貫性を持たせます。次に、$T \nvdash G_T$、つまり $n$ ごとに 2 番目の項目 $\mathsf{Q} \vdash \neg \mathrm{Prf}_T(\bar{n}, \overline{\ulcorner G_T \urcorner})$ になります。 $\mathfrak{N} \models \mathsf{Q}$ 以降、これらの文は $\mathfrak{N}$ に当てはまり、$\mathbb{N}$ の各要素は数値の値です。したがって、二条件と健全性による $\mathfrak{N} \models \neg \mathrm{Prov}_T(\overline{\ulcorner G_T \urcorner})$、および $\mathfrak{N} \models G_T$。
2. $T \vdash \neg G_T$ と仮定します。理論 $T$ は一貫しているので、パート 1 では $T \nvdash G_T$、各 $n$ では $T \vdash \neg \mathrm{Prf}_T(\bar{n}, \overline{\ulcorner G_T \urcorner})$ となります。 $T \vdash \neg G_T$ と二条件付き $T \vdash \exists x \, \mathrm{Prf}_T(x, \overline{\ulcorner G_T \urcorner})$ から。 $\varphi(x) = \mathrm{Prf}_T(x, \overline{\ulcorner G_T \urcorner})$ の場合、これは $T$ が $\omega$ に一貫性がないことを示しています。
:::

この結果が最初の **不完全性定理** です。 @fig:inc-goedel-sentence は証明の 2 つのケースを示しています。 $\mathsf{PA}$ 理論は $\mathfrak{N}$ で真であるため、$\omega$ の矛盾がなく、$G_{\mathsf{PA}}$ は $\mathsf{PA}$ が決定しない算術の真の文です。公理のセットが決定可能である限り、真の公理による $\mathsf{PA}$ の各拡張にも同じことが当てはまります。

::: figure fig:inc-goedel-sentence {fig=f2-inc-goedel-sentence width=0.95}
@thm:inc-firstの2つのケース。左: $G_T$ の派生にはコード $n$ があるため、$T$ は $\mathrm{Prov}_T(\overline{\ulcorner G_T \urcorner})$ とその否定を証明し、$T$ は矛盾します。右: $\neg G_T$ の導出により、$T$ は $\exists x \, \mathrm{Prf}_T(x, \overline{\ulcorner G_T \urcorner})$ を証明しますが、$T$ は各 $n$ の $\mathrm{Prf}_T(\bar{n}, \overline{\ulcorner G_T \urcorner})$ を反駁し、$T$ は $\omega$ と矛盾します。
:::

この証明では、式 $\mathrm{Diag}$ と $\mathrm{Prf}_T$ に対して、明示された 1 つの結果 @prop:inc-representability を使用します。他のすべてはこの章で証明されます。パート 2 には $\omega$ の一貫性が必要ですが、文を変更するとこの条件が削除されます。 $\mathrm{Neg}(y, w)$ を $\mathsf{Q}$ で計算可能な関数 $\ulcorner \varphi \urcorner \mapsto \ulcorner \neg \varphi \urcorner$ を表す式とし、$z \leq x$ を $\exists v \, (v + z = x)$ の略とします。対角補題は次のような文 $R_T$ を与えます。
$$ \mathsf{Q} \vdash R_T \leftrightarrow \forall x \, \Bigl( \mathrm{Prf}_T(x, \overline{\ulcorner R_T \urcorner}) \to \exists z \, \bigl( z \leq x \wedge \exists w \, (\mathrm{Neg}(\overline{\ulcorner R_T \urcorner}, w) \wedge \mathrm{Prf}_T(z, w)) \bigr) \Bigr) . $$
それは、「私が証明可能であれば、私の否定はそれより大きくないコードで証明されます」と述べています。 J. Barkley Rosser さんがこの文 [@rosser1936] を見つけました。

::: corollary cor:inc-rosser (ロッサーの定理)
$T$ を、$\mathsf{Q}$ を含み、決定可能な一連の公理を持つ $\mathcal{L}_A$ 内の一貫した理論であるとします。次に$T \nvdash R_T$と$T \nvdash \neg R_T$。つまり、$T$は完成していません。
:::

証明は @thm:inc-first の証明に従い、コードの比較は $\omega$ の一貫性を置き換えます。 @exr:inc-rosser がそれを要求します。

## 第二定理

$T$ の一貫性は導出に関する記述なので、算術的な文が含まれています。式 $\bot$ の数は、@ex:inc-codes により $\ulcorner \bot \urcorner = 4$ になります。しましょう
$$ \mathrm{Con}_T = \neg \mathrm{Prov}_T(\bar{4}) , $$
これは、「$T$ からの派生は $\bot$ で終わるものはない」というものです。 $T$ が一貫している場合にのみ、$\mathfrak{N}$ に当てはまります。 2 番目の定理は、$T$ は $\mathrm{Con}_T$ を証明できないことを示しています。その証明は、$T$ 内の最初の定理のパート 1 を形式化します。これには、$\mathrm{Prov}_T$ に関する 3 つの事実が必要です。

::: proposition prop:inc-derivability-conditions (導出可能性の条件が記載されている)
$T$ を、$\mathsf{PA}$ を含み、決定可能な一連の公理を持つ $\mathcal{L}_A$ 内の理論とする。 @def:inc-provability-predicate のような式 $\mathrm{Prf}_T$ があり、すべての文が $\varphi$ および $\psi$ になります。

- D1: $T \vdash \varphi$ の場合は $T \vdash \mathrm{Prov}_T(\overline{\ulcorner \varphi \urcorner})$。
- D2: $T \vdash \mathrm{Prov}_T(\overline{\ulcorner \varphi \to \psi \urcorner}) \to \bigl( \mathrm{Prov}_T(\overline{\ulcorner \varphi \urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner \psi \urcorner}) \bigr)$;
- D3: $T \vdash \mathrm{Prov}_T(\overline{\ulcorner \varphi \urcorner}) \to \mathrm{Prov}_T(\overline{\ulcorner \mathrm{Prov}_T(\overline{\ulcorner \varphi \urcorner}) \urcorner})$。
:::

D1 は、$\mathrm{Prf}_T$ の各選択肢に対する上記の最初の項目です。 D2 は、$T$ が ${\to}\mathrm{E}$ というルールを知っていると言います。これは 2 つの導出を 1 つに結合します。 D3 は、$T$ は D1 を知っていると言っていますが、それが難しい部分です。文 $\mathrm{Prov}_T(\overline{\ulcorner \varphi \urcorner})$ は $\Sigma_1$ 文と等価であり、$\mathsf{Q}$ という @sec:pa-proves の議論を $\mathsf{PA}$ の中で D3 の証明が真の $\Sigma_1$ 文をそれぞれ証明します。 D2 と D3 は、@prop:inc-representability の証明が @prop:inc-derivation-check のプログラムから構築される式 $\mathrm{Prf}_T$ に当てはまりますが、同じセットを表す他の式では失敗する可能性があります。 [@smith2013] では、3 つの条件とその証明について説明します。

::: theorem thm:inc-second (ゲーデルの第二不完全性定理)
$T$ を、$\mathsf{PA}$ を含み、決定可能な公理セットを持つ $\mathcal{L}_A$ の一貫した理論とし、@prop:inc-derivability-conditions と同様に $\mathrm{Prf}_T$ を使用します。続いて$T \nvdash \mathrm{Con}_T$。
:::

::: proof
$\mathrm{Prov}_T(\overline{\ulcorner G_T \urcorner})$という文を$P$と書くと、$T \vdash G_T \leftrightarrow \neg P$になります。 $T \vdash P \to \mathrm{Prov}_T(\bar{4})$を表示します。 $T \vdash G_T \to \neg P$ から、第 3 章のルールに従って $T \vdash G_T \to (P \to \bot)$ が得られます。D1 は $T \vdash \mathrm{Prov}_T(\overline{\ulcorner G_T \to (P \to \bot) \urcorner})$ を与え、D2 を 2 回使用すると、次の結果が得られます。
$$ T \vdash P \to \bigl( \mathrm{Prov}_T(\overline{\ulcorner P \urcorner}) \to \mathrm{Prov}_T(\bar{4}) \bigr) . $$
D3 に $\varphi = G_T$ を指定すると、$T \vdash P \to \mathrm{Prov}_T(\overline{\ulcorner P \urcorner})$ になります。 2 つを合わせると $T \vdash P \to \mathrm{Prov}_T(\bar{4})$ になります。対偶表現を考えてみましょう: $T \vdash \mathrm{Con}_T \to \neg P$、したがって $T \vdash \mathrm{Con}_T \to G_T$。 $T \vdash \mathrm{Con}_T$ の場合は $T \vdash G_T$ となり、これは @thm:inc-first のパート 1 と矛盾します。
:::

証明は、最初の定理のパート 1、「$T$ が矛盾しない場合、$T \nvdash G_T$」であり、$T$ 内で実行されます。 $G_T$ は証明できないと言っているので、$T \vdash \mathrm{Con}_T \to G_T$ が得られ、$\mathrm{Con}_T$ は定理になりません。特に、$\mathsf{PA}$ は $\mathrm{Con}_{\mathsf{PA}}$ を証明せず、理論 $\mathsf{PA} \cup \{\neg \mathrm{Con}_{\mathsf{PA}}\}$ は一貫しています。

::: check chk:inc-statements
1. $\mathsf{PA} \nvdash \neg G_{\mathsf{PA}}$ が @thm:inc-first のパート 2 から続くことを示します。
2. 理論 $T = \mathsf{Q} \cup \{G_{\mathsf{Q}}\}$ には $\mathsf{Q}$ が含まれており、決定可能な公理セットと $T \vdash G_{\mathsf{Q}}$ があります。 @thm:inc-firstを$T$に適用します。 $T$ が決定しない文はどれですか?
3. $T$ を矛盾させます。 $T \vdash G_T$ と $T \vdash \mathrm{Con}_T$ を表示します。 2 つの定理のうち、このケースを除外する仮説はどれですか?
:::
