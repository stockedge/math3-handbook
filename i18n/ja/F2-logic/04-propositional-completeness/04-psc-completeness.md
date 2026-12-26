---
title: 完全性定理
---

ここで、最大一貫性集合から代入を読み取り、それが集合の公式を正確に真にすることを証明します。リンデンバウムの補題を使用すると、これは一貫した各集合が充足可能であることを証明し、完全性は @prop:psc-completeness-form に続きます。

## 真実の補題

$\Gamma^*$ を最大の一貫したセットとする。すべての変数に代入 $v$ を定義します。
$$ v(p) = \begin{cases} 1 & \text{if } p \in \Gamma^*, \\ 0 & \text{if } p \notin \Gamma^*. \end{cases} $$
定義では変数のみが参照されます。次の補助定理は、公式が従うことを示しています。

::: lemma lem:psc-truth-lemma (真理補題)
$\Gamma^*$ を最大整合セットとし、$v$ を上記の割り当てとします。各式 $\varphi$: $\varphi \in \Gamma^*$ の場合に限り、$\overline{v}(\varphi) = 1$。
:::

::: proof
数式 (@thm:plf-induction-formulas) の帰納法により。 @sec:psc-soundness と同様、$\neg \psi$ は 2 つの意味の結合を表す $\psi \to \bot$ および $\psi \leftrightarrow \chi$ を表すため、変数 $\bot$、$\wedge$、$\vee$、および $\to$ を扱います。 @prop:psc-maximal-propertiesのパーツを使用しております。

1. 変数 $p$ の場合、クレームは $v$ の定義です。
2. パート 2 による $\overline{v}(\bot) = 0$、および $\bot \notin \Gamma^*$。
3. $\overline{v}(\psi) = 1$ および $\overline{v}(\chi) = 1$ の場合に限り、$\overline{v}(\psi \wedge \chi) = 1$。帰納法の仮説により、これは $\psi \in \Gamma^*$ および $\chi \in \Gamma^*$ の場合にのみ成り立ちます。パート 4 では、$\psi \wedge \chi \in \Gamma^*$ の場合にのみ成り立ちます。
4. $\overline{v}(\psi) = 1$ または $\overline{v}(\chi) = 1$ の場合に限り、$\overline{v}(\psi \vee \chi) = 1$、$\psi \in \Gamma^*$ または $\chi \in \Gamma^*$ の場合に限り、パート 5 による $\psi \vee \chi \in \Gamma^*$ の場合に限り。
5. $\overline{v}(\psi) = 0$ または $\overline{v}(\chi) = 1$ の場合に限り、$\overline{v}(\psi \to \chi) = 1$、$\psi \notin \Gamma^*$ または $\chi \in \Gamma^*$ の場合に限り、パート 6 による $\psi \to \chi \in \Gamma^*$ の場合に限り。
:::

::: lean lem:psc-truth-lemma
:::

真理の補題は、導出と真理が出会う場所です。 @prop:psc-maximal-properties の各部分は 1 つの接続詞のルールで証明されており、帰納法の各ケースでは同じ接続詞の真理値表が使用されます。 @fig:psc-truth-lemma は 1 つの公式の帰納法に従います。

::: figure fig:psc-truth-lemma {fig=f2-psc-truth-lemma width=0.8}
$p \in \Gamma^*$、$q \notin \Gamma^*$、および $r \notin \Gamma^*$ を含む最大一貫集合 $\Gamma^*$ の、$(p \wedge \neg q) \to (q \vee r)$ の形成ツリー上の真理補題。リーフは $v$ から値を取得します。それらの上の各ノードは、接続語の @prop:psc-maximal-properties の部分によって、その値が $1$ であるとき、正確に $\Gamma^*$ (マーク付き) になります。ルートは $\Gamma^*$ になく、その値は $0$ です。
:::

## 完全性

::: theorem thm:psc-completeness (完全性)
1. 一貫した式のセットはそれぞれ満たされます。
2. 式の各セット $\Gamma$ と各式 $\varphi$: $\Gamma \models \varphi$ の場合は、$\Gamma \vdash \varphi$。
:::

::: proof
1. $\Gamma$ を一貫性のあるものにします。リンデンバウムの補題 (@thm:psc-lindenbaum) により、最大一貫集合 $\Gamma^*$ の場合は $\Gamma \subseteq \Gamma^*$ になります。 $v$ を $\Gamma^*$ から定義された割り当てとします。各 $\varphi \in \Gamma^*$、特に各 $\varphi \in \Gamma$ の @lem:psc-truth-lemma、$\overline{v}(\varphi) = 1$。したがって、$v$ は $\Gamma$ を満たします。
2. これは、@prop:psc-consistent-iff と @prop:psc-completeness-form によるパート 1 の続きです。
:::

::: lean thm:psc-completeness
:::

**完全性定理**と健全性定理を組み合わせると、この章で証明しようとしている一致が得られます。

::: corollary cor:psc-strong-completeness (健全性と完全性)
式の各セット $\Gamma$ と、$\Gamma \models \varphi$ の場合に限り、各式 $\varphi$、$\Gamma \vdash \varphi$。一連の式は、それが満足可能な場合にのみ一貫性を持ちます。特に、$\varphi$ がトートロジーである場合に限り、$\vdash \varphi$ が使用されます。
:::

::: proof
最初のクレームは、@thm:psc-completeness のパート 2 を含む @thm:psc-soundness です。 2 つ目は、@thm:psc-completeness のパート 1 を含む @cor:psc-satisfiable-consistent です。 $\models \varphi$ は $\varphi$ がトートロジーであると言っているため、最後の主張は $\Gamma = \varnothing$ の場合です。
:::

::: lean cor:psc-strong-completeness
:::

$\Gamma = \varnothing$ の場合は *弱い完全性 * と呼ばれます。 $\Gamma$の各セットの形状は、無限のものでも*強い完成度*であり、@sec:psc-compactnessではコンパクトさを与える形状です。 E. ポストは 1921 年に、命題論理の公理系の証明可能な公式がまさにトートロジー [@post1921] であることを証明しました。

完全性の証明は派生を生成しません。これは、$\Gamma$ からの $\varphi$ の導出が存在しない場合、対抗モデルが存在することを示しており、したがって導出が見つからなくても存在することを示しています。 $n$ 変数を含むトートロジー $\varphi$ の場合、テーブル (@exr:psc-rows) の $2^n$ 行に続く直接構築によって導出を見つけることができます。有限の $\Gamma$ に対して常に機能する粗雑な方法もあります。すべての派生をサイズ順にリストし、$\Gamma$ から $\varphi$ が派生するま​​で @alg:pnd-check でそれぞれをチェックします。完全性により、検索は $\Gamma \models \varphi$ で終了します。

## 導出可能性の決定

::: corollary cor:psc-decidable (導出可能性は決定可能です)
数式の有限集合 $\Gamma$ と数式 $\varphi$ に対して、$\Gamma \vdash \varphi$ かどうかを決定するアルゴリズムがあります。
:::

::: proof
@cor:psc-strong-completeness により、$\Gamma \vdash \varphi$ は $\Gamma \models \varphi$ のときに正確に成立します。 $\Gamma$ と $\varphi$ の式の真理値表は、$\Gamma \models \varphi$ (@alg:plf-truth-table) を決定します。 $\Gamma$ と $\varphi$ の変数の有限個の行を確認します。
:::

::: lean cor:psc-decidable
:::

これは、第 3 章のルールでは答えられなかった質問に答えます。派生が存在しない場合、派生の検索は永久に実行される可能性があります。対抗モデルの検索は、$2^n$ 行の後に停止します。 2 つの検索を組み合わせて質問を決定し、テーブル自体も決定します。 @sec:psc-soundness のプログラム `Countermodel` は、多くの入力に対してより速く同じ答えを返します。同様に、有限集合の一貫性も決定可能です。$\Gamma$ は、その式の結合が満足できる場合に正確に一貫性を持ちます。

テーブルの時間は変数の数に応じて指数関数的になります。多項式時間で導出可能性を決定するアルゴリズムは知られていません。質問 $\vdash \varphi$ は、$\varphi$ がトートロジーであるかどうか、つまり $\neg \varphi$ が充足不可能であるかどうかを尋ねます。第2章のSATの問題の答えを逆にしたものです。

::: check chk:psc-completeness
1. $\Gamma^*$ に $p$、$\neg q$、$r$ を含めます。 $(p \to q) \vee r$は含まれていますか？真理補題を使用し、導出なしで答えてください。
2. 真理補題の格 $\to$ は @prop:psc-maximal-properties のどの部分を使用しますか?その部分は自然演繹のどのルールを使用しましたか?
3. @cor:psc-strong-completeness により、$p \to (q \to p)$ は導出可能ですか? $(p \to q) \to p$ですか？
:::
