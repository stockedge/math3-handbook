---
title: 第二定理とレーブの定理
---

F2 の第 2 不完全性定理 (@thm:inc-second) は、決定可能な公理を備えた一貫した理論 $T \supseteq \mathsf{PA}$ は $\mathrm{Con}_T$ を証明できないと述べています。その証明には、@sec:ginc-halting が証明したロッサーの定理 (@cor:inc-rosser) と同様に、F2 が述べた導出可能条件 (@prop:inc-derivability-conditions) が使用されました。このセクションでは、条件がどこから来てレーブの定理を導出するのかを説明します。レーブの定理はその 2 番目の定理の例です。

$T$ をそのような理論とします。 「$x$ は $T$ からの文 $y$ の派生をコード化する」という関係は決定可能であり、$\mathrm{Prf}_T(x, y)$ を @thm:ginc-representability の証明がそれに対して構築する式とする。 $\mathrm{Prov}_T(\overline{\ulcorner \varphi \urcorner})$ (@def:inc-provability-predicate) の場合は $\Box \varphi$ と書きます。したがって、$\mathrm{Con}_T$ は $\neg \Box \bot$ になります。

::: proposition prop:ginc-derivability (Derivability conditions) {lean="none: Mathlib has no proof system for first order logic"}
すべての文 $\varphi$ および $\psi$:

- D1: $T \vdash \varphi$ の場合は $T \vdash \Box \varphi$。
- D2: $T \vdash \Box (\varphi \to \psi) \to (\Box \varphi \to \Box \psi)$;
- D3: $T \vdash \Box \varphi \to \Box \Box \varphi$。

この$\mathrm{Prf}_T$の@prop:inc-derivability-conditionsです。 D1 は、$\mathsf{Q}$ の関係を表すすべての式に当てはまります。 D2 と D3 は他の同様の式でも失敗する可能性があり、この章ではそれらを参照とともに説明します。
:::

::: proof
D1 の場合、$T$ からの $\varphi$ の派生を $n$ にコーディングさせます。次に、$\mathrm{Prf}_T$ が関係を表し、${\exists}\mathrm{I}$ から $\mathsf{Q} \vdash \Box \varphi$ が得られるため、$\mathsf{Q} \vdash \mathrm{Prf}_T(\bar{n}, \overline{\ulcorner \varphi \urcorner})$ になります。 D2とD3は[@hilbertbernays1939; @smith2013]で証明されています。
:::

D2 は、$T$ が手口を知っていると述べています。$\varphi \to \psi$ と $\varphi$ の 2 つの派生が、$\psi$ の 1 つに結合されます。その証明には、結合導出のコードが正しく計算されていることを検証するために $\mathsf{PA}$ が必要です。

D3 は、形式化された $\Sigma_1$ 完全性、つまり各 $\Sigma_1$ 文 $\sigma$ の $\mathsf{PA} \vdash \sigma \to \Box \sigma$ に基づいています。これは、$\mathsf{PA}$ 内で有界公式の帰納法によって実行される @thm:ginc-sigma-one-complete の証明であり、$\mathsf{Q}$ だけでは十分ではありません。 $z \preceq w$ は $\to$ の下に無制限の $\exists v$ を隠すため、@thm:ginc-representability の式 $\psi$ は、書かれたとおりの $\Sigma_1$ ではありません。しかし、$\mathsf{PA} \vdash z \preceq w \leftrightarrow z < S(w)$。これにより、$u < S(z)$ が $\forall u$ に結合されるため、$\mathsf{PA}$ は、$\Box \varphi$ が $\Sigma_1$ 文 $\sigma$ と同等であることを証明します。 $\sigma$ の形式化された完全性では、D1 と D2 が $\sigma$ と $\Box \varphi$ の間で $\Box$ の下で渡されるため、D3 が得られます。 @fig:ginc-derivabilityは各条件が何を動かすかを示しています。

::: figure fig:ginc-derivability {fig=f5-ginc-derivability width=1.0}
導出可能性の条件。 D1 は、$T$ の定理を $T$ に関する定理に変換します。 D2 は、$\Box$ に基づく手口です。 D3 は、$T$ 内で証明された D1 です。$\mathsf{PA}$ が $\Sigma_1$ 文と同等であることを証明する $\Box \varphi$ から、$T$ は $\Box \Box \varphi$ を導き出します。
:::

## レブの定理

ヘンキンは、「私は証明可能です」という文 $H$ と $T \vdash H \leftrightarrow \Box H$ について質問しました。対角補題はそのような文を与えます。レーブの答えは、$T$ がそれらを証明し、**レーブの定理** がさらに [@lob1955] を示しているというものです。

::: theorem thm:ginc-lob (Löb's theorem) {lean="none: Mathlib has no proof system for first order logic"}
$T$ を $\mathsf{PA}$ を含み、決定可能な公理を持つ $\mathcal{L}_A$ 内の理論とし、$\varphi$ を文とします。 $T \vdash \Box \varphi \to \varphi$の場合は$T \vdash \varphi$。
:::

::: proof
$\mathrm{Prov}_T(y) \to \varphi$ に対角補題 (@thm:inc-diagonal) を適用すると、$T \vdash L \leftrightarrow (\Box L \to \varphi)$ を持つ文 $L$ ができます。 $T \vdash L \to (\Box L \to \varphi)$ から、D1 を 1 回、D2 を 2 回実行すると、
$$ T \vdash \Box L \to (\Box \Box L \to \Box \varphi) . $$
D3、$T \vdash \Box L \to \Box \varphi$付き。仮説により、$T \vdash \Box L \to \varphi$、そして $L$ の選択により $T \vdash L$ となります。次に、D1 は $T \vdash \Box L$ を与えるので、$T \vdash \varphi$ になります。
:::

@fig:ginc-lob が手順をレイアウトします。 $\varphi = \bot$ の場合、レーブの定理により、$T \vdash \neg \Box \bot$ の場合は $T \vdash \bot$ になります。したがって、一貫した $T$ は 2 番目の定理である $\mathrm{Con}_T$ を証明しません。証明では @thm:inc-first はまったく使用されません。

::: figure fig:ginc-lob {fig=f5-ginc-lob width=1.0}
レーブの定理の証明。対角補題は $L$ を与えます。これは、「証明可能であれば、$\varphi$」を示します。導出可能条件は $\Box L \to \Box \varphi$ を示しますが、仮説により $\Box L \to \varphi$、つまり $L$ に変わります。 D1 は $\Box L$ を与え、modus ponens は $\varphi$ を与えます。
:::

レーブの定理は、$T$ が自身の健全性についてどう考えているかも示しています。 $\Box \varphi \to \varphi$ という文は、「$T$ が $\varphi$ を証明すれば、$\varphi$ になる」と述べています。定理によれば、$T$ は $T$ が証明するのは $\varphi$ についてのみ証明されます。したがって、$T$ は、たとえ 1 つの証明不可能な文であっても、それ自体の健全性を証明できません。

::: check chk:ginc-second
1. $\mathrm{Con}_T$ は $\Sigma_1$ 文ですか、それとも $\Pi_1$ 文ですか?
2. $T$ はヘンキンの質問の文 $H$ を証明しますか?
3. レーブの証明で複数回使用されるのは D1、D2、D3 のうちどれですか?
:::
