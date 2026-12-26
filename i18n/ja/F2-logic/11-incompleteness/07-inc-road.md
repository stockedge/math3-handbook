---
title: 定理の限界と今後の道のり
---

不完全性定理は、サポートされていない形式で引用されることがよくあります。このセクションでは、まず彼らが語らないことを列挙します。次に、もう 1 つの結果、証明可能性の決定不可能性を導き出し、F5 の計算可能性が証明するものをリストします。

## 定理が語らないこと

@thm:inc-firstの各仮説が必要です。 @fig:inc-map はこの巻の理論を配置します。

1. それぞれの算術理論が不完全というわけではありません。 Presburger の算術演算は完全であり、決定可能です (@thm:pa-presburger-complete)。この言語には乗算がないため、$\mathsf{Q}$ は含まれず、@thm:inc-first は適用されません。
2. 理論 $\operatorname{Th}(\mathfrak{N})$ には $\mathsf{Q}$ が含まれており、完全です (@prop:dfn-th-complete)。したがって、その公理セットは決定不可能であり、それをリストするプログラムはありません (@exr:inc-th-not-listable)。不完全性はプログラムがチェックできる理論の特性であり、算術の特性ではありません。
3. $G_T$ という文は、絶対的な意味では「真実ではあるが証明できない」ものです。 $\mathfrak{N}$ では真実ですが、$T$ では証明できません。理論 $T \cup \{G_T\}$ がそれを証明しており、この理論にはそれが決定しないという独自の文 $G_{T \cup \{G_T\}}$ があります。
4. 第 2 定理は、$\mathsf{PA}$ の整合性が疑わしいとは言っていません。 $\mathsf{PA}$は$\mathrm{Con}_{\mathsf{PA}}$を証明しないと書かれています。より強力な理論がそれを証明しています。集合論は、$\mathfrak{N}$ が $\mathsf{PA}$ のモデルであることを証明するため、健全性によって $\mathrm{Con}_{\mathsf{PA}}$ を証明します。 F13 証明理論は、順序数 $\varepsilon_0$ に沿った帰納法という 1 つの追加原理を使用して、弱い理論で $\mathrm{Con}_{\mathsf{PA}}$ を証明します。
5. 定理にはプログラムでチェックできる理論が必要ですが、リストがあれば十分です。プログラムが $T$ の公理 $\alpha_0, \alpha_1, \dots$ をリストする場合、$\alpha_n$ を $\alpha_n$ のコピー $n + 1$ の論理積で置き換えます。新しい公理セットには同じ定理があり、それは決定可能です。コピーを数え、そのインデックスまでリストを実行します。

::: figure fig:inc-map {fig=f2-inc-map width=0.95}
算術の理論。 Presburger 算術 $\mathsf{Pr}$ は完全で決定可能ですが、$\mathsf{Q}$ は含まれません。理論 $\mathsf{Q} \subseteq \mathsf{PA} \subseteq \mathsf{PA} \cup \{\mathrm{Con}_{\mathsf{PA}}\}$ には決定可能な公理セットがあり、完全ではありません。 $\operatorname{Th}(\mathfrak{N})$ 理論にはそれらすべてが含まれており、完全であり、それをリストするプログラムはありません。
:::

## 確率は決定できない

タルスキーの定理の対角論は、$\mathsf{Q}$ で表される各セットに対して機能します。 $T$ の一連の定理を使用すると、次の結果が得られます。ここでの $T$ 理論には、決定可能な一連の公理が必要ありません。

::: corollary cor:inc-church (確率の決定不可能性)
1. $T$ を、$\mathsf{Q}$ を含む $\mathcal{L}_A$ における一貫した理論とする。その場合、各文 $\sigma$ について、$T \vdash \sigma$ かどうかを決定するプログラムはありません。
2. $\mathcal{L}_A$ の各文 $\sigma$ について、$\sigma$ が有効かどうかを決定するプログラムはありません。
:::

::: proof
1. プログラムが $T \vdash \sigma$ かどうかを決定するとします。次に、プログラムは、$T$ の定理のゲーデル数の集合 $D$ のメンバーシップを決定します。@alg:inc-decode で数値をデコードし、それが文であることをテストし、最初のプログラムを実行します。 @prop:inc-representability のパート 2 により、式 $\theta(y)$ は $\mathsf{Q}$ の $D$ を表します。対角補題を $\neg \theta(y)$ に適用すると、$\sigma$ と $\mathsf{Q} \vdash \sigma \leftrightarrow \neg \theta(\overline{\ulcorner \sigma \urcorner})$ が得られます。 $T \vdash \sigma$ の場合、$\ulcorner \sigma \urcorner \in D$、つまり $\mathsf{Q} \vdash \theta(\overline{\ulcorner \sigma \urcorner})$、つまり $\mathsf{Q} \vdash \neg \sigma$ となり、$T$ は矛盾します。 $T \nvdash \sigma$の場合は$\mathsf{Q} \vdash \neg \theta(\overline{\ulcorner \sigma \urcorner})$、つまり$\mathsf{Q} \vdash \sigma$、そして$T \vdash \sigma$となります。どちらの場合も不可能です。
2. $\kappa$ を $\mathsf{Q}$ の 8 つの公理の積とします。文 $\sigma$ は、${\to}\mathrm{I}$ と ${\to}\mathrm{E}$ により、$\vdash \kappa \to \sigma$ の場合に限り、健全性と完全性定理 (@thm:henk-completeness) により、$\kappa \to \sigma$ が有効な場合に限り、$\mathsf{Q}$ の定理です。したがって、有効性を決定するプログラムは、$\mathsf{Q}$ における確率性も決定します。 $\mathsf{Q}$ 理論は $\mathfrak{N} \models \mathsf{Q}$ 以来一貫しており、パート 1 が適用されます。
:::

パート 2 は、言語 $\mathcal{L}_A$ [@church1936; @turing1937] のチャーチの定理 (@thm:henk-church) の形式です。 @prop:henk-listable では、無効な $\mathcal{L}_A$ の文をリストするプログラムがないことを示します。パート 1 では、@cor:inc-rosser の結論の 2 番目の証明も示します。公理のリスト可能なセットを含む完全な理論は決定可能 (@rem:dfn-complete-decidable) ですが、パート 1 まででは、$\mathsf{Q}$ を含む一貫した $T$ は決定可能ではありません。したがって、そのような$T$は完成していません。この証明は、$T$ が決定しない文に名前を付けません。

## F5 が証明するもの

この章では、表現可能性定理 (@prop:inc-representability) と導出可能性条件 (@prop:inc-derivability-conditions) という 2 つの結果について説明します。どちらもプログラムの正確な定義が必要です。 F5 の計算可能性がそれを示し、@fig:inc-road はパーツがどのように適合するかを示します。

::: figure fig:inc-road {fig=f2-inc-road width=0.95}
この章の結果。破線の端を持つボックスはここで説明されており、F5: 表現可能性と導出可能性の条件で証明されています。この章では、他のボックス、@sec:inc-numbering のコーディングと @sec:inc-beta の $\beta$ 関数から証明されます。
:::

F5 は、マシンや再帰などのいくつかの方法で計算可能な関数を定義し、その定義が一致することを証明します。これは、セットとその補集合の両方がリスト可能である場合に限り、セットが決定可能であること、および停止するプログラムのセットはリスト可能だが決定可能ではないことを証明します。 @sec:inc-betaの$\beta$関数で@prop:inc-representabilityを証明します。 F8 モデル理論は、$\mathsf{PA}$ の非標準モデルに戻ります。ここで、$\neg G_{\mathsf{PA}}$ は true であり、$\mathrm{Prov}_{\mathsf{PA}}$ の証人は非標準数です。 F13 証明理論は、上記のように $\mathsf{PA}$ の強度を測定し、$\mathrm{Con}_{\mathsf{PA}}$ を証明します。

::: check chk:inc-road
1. プレスバーガー算術には決定可能な一連の公理があり、一貫性があります。 @thm:inc-first のどの仮説が失敗しますか?
2. $\mathfrak{M}$ を $\mathsf{PA} \cup \{\neg G_{\mathsf{PA}}\}$ のモデルとします。 $\mathfrak{M} \models \mathrm{Prf}_{\mathsf{PA}}[c, \ulcorner G_{\mathsf{PA}} \urcorner]$ を持つ要素 $c$ が数値の値ではない理由を説明してください。
3. @cor:inc-church のパート 1 には決定可能な公理セットが必要ないのに、@thm:inc-first には必要な理由は何ですか?
:::
