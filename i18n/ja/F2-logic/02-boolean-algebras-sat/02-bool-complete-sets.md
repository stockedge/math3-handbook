---
title: 接続詞の完全なセット
---

正規形定理には 2 番目の解釈があります。式ではなくテーブルから開始され、$\neg$、$\wedge$、$\vee$ のみを使用して式を構築します。したがって、これら 3 つの接続詞で各テーブルを表現できます。このセクションでは、主張を正確にし、他の接続詞のどのセットが同じことができるかを尋ねます。

## ブール関数

::: definition def:bool-function (ブール関数)
$n$ 引数の **ブール関数** は関数 $f \colon \{0, 1\}^n \to \{0, 1\}$ です。
:::

::: lean def:bool-function
:::

第 1 章では、これらの真理関数を呼び出して数えました。それらは $2^{2^n}$ 個あります (@prop:plf-truth-function-count)。 $\operatorname{var}(\varphi) \subseteq \{p_1, \dots, p_n\}$ を含む式 $\varphi$ にはブール関数 $f_\varphi$ があり、$v(p_i) = a_i$ との代入の場合は $f_\varphi(a_1, \dots, a_n) = \overline{v}(\varphi)$ になります。このような 2 つの式は、同じ機能を持つ場合、まったく等価です。

$k$ の場所との結合は、$k$ 引数のブール関数、そのテーブルによって与えられます。第 1 章の 5 つの接続詞がこの種で、$\bot$ は 0 桁の接続詞です。新しい例は、$p \uparrow q$ と書かれた NAND で、両方の部分の値が 1 の場合にのみ値 0 になります。F1 では、$\neg(p \wedge q)$ でした。ここではそれ自体が接続詞です。

::: definition def:bool-complete-set (機能的に充実したセット)
接続詞のセット $S$ は、各 $n \geq 1$ について、$n$ 引数の各ブール関数が、$S$ の接続詞と変数 $p_1, \dots, p_n$ のみを使用する式の関数である場合、**機能的に完全です**。
:::

::: lean def:bool-complete-set
:::

::: theorem thm:bool-functional-completeness (機能の完全性)
$\{\neg, \wedge, \vee\}$ セットは機能的に完成しています。
:::

::: proof
$f$ を $n \geq 1$ 引数のブール関数とします。 $f$ がどこかで値 1 を取る場合、$a$ と $f(a) = 1$ の行から構築された @thm:bool-normal-form の証明の式 $\delta$ は関数 $f$ を持ち、$\neg$、$\wedge$、および $\vee$ のみを使用します。 $f$ が定数 0 の場合、式 $p_1 \wedge \neg p_1$ には関数 $f$ があります。
:::

::: lean thm:bool-functional-completeness
:::

## その他のコンプリートセット

$\neg$、$\wedge$、$\vee$ を $S$ で表現できれば、それぞれを @thm:bool-functional-completeness の式に置き換えることができるため、集合 $S$ が完成します。 F1 では、これをいくつかのセット (@exr:stmt-complete-sets、@exr:stmt-nand) で行いました。論理の法則により、次のようになります。

- $\psi \vee \chi \equiv \neg(\neg \psi \wedge \neg \chi)$ 以来、$\{\neg, \wedge\}$ は完了しており、同様に $\{\neg, \vee\}$ も完了しています。
- $\neg \psi \equiv \psi \to \bot$ と $\psi \vee \chi \equiv \neg \psi \to \chi$、そして $\{\neg, \vee\}$ が使用できるため、$\{\to, \bot\}$ は完了です。
- $\neg \psi \equiv \psi \uparrow \psi$と$\psi \wedge \chi \equiv (\psi \uparrow \chi) \uparrow (\psi \uparrow \chi)$以来、$\{\uparrow\}$が完成しました。

最後の事実はハードウェアにとって重要です。 @fig:bool-nand-gates が $\neg$、$\wedge$、$\vee$ で示すように、1 種類の NAND ゲートから構築されたチップは各ブール関数を計算できます。

::: figure fig:bool-nand-gates {fig=f2-bool-nand-gates width=0.95}
NANDゲートで構成された3つの回路。左: 両方の入力が $p$ に等しい 1 つのゲートは、$\neg p$ を計算します。中央: $p$ と $q$ の NAND と、それに続く $p \wedge q$ の計算を否定するゲート。右: 2 つのゲートは $p$ と $q$ を否定し、3 番目のゲートは $\neg p \uparrow \neg q$ (つまり $p \vee q$) を計算します。
:::

## 完了していないセット

セットが不完全であることを証明するには、セットの各式が持つプロパティと、一部のブール関数に欠けているプロパティを見つけます。次に、式の帰納法によって、それぞれの式がその性質を持っていることを証明します。

::: proposition prop:bool-monotone-incomplete (完成していないセット)
$\varphi$ を、$\wedge$、$\vee$、および $\to$ のみを含む変数から構築された式とします。次に、各変数に 1 を与える代入 $v$ の $\overline{v}(\varphi) = 1$。したがって、$\{\wedge, \vee, \to\}$ は機能的には完全ではありません。
:::

::: proof
$\varphi$ の誘導により。変数 $p$ の値は $v(p) = 1$ です。 $\varphi = \psi \circ \chi$ と $\circ \in \{\wedge, \vee, \to\}$ の場合、仮説は $\psi$ と $\chi$ に値 1 を与え、$1 \wedge 1$、$1 \vee 1$、および $1 \to 1$ はすべて 1 に等しくなります。したがって、関数 $f(a) = 1 - a$ または $\neg p$ をもつ式はセット全体にありません。
:::

::: lean prop:bool-monotone-incomplete
:::

セット $\{\wedge, \vee\}$ の場合、2 番目のプロパティが保持されます。 $\{0, 1\}^n$ 座標を座標ごとに注文するため、$i$ ごとに $a_i \leq b_i$ の場合は $a \leq b$ になります。 $a \leq b$ が $f(a) \leq f(b)$ を暗黙的に示す場合、ブール関数 $f$ は *monotone* になります。 $\wedge$ と $\vee$ の関数は単調関数であり、帰納法により $\wedge$ と $\vee$ の各式は単調関数になります。実際、2 つの定数以外の各単調関数は次のような式の関数です。@thm:bool-functional-completeness の証明では、接続詞 (@exr:bool-complete-sets) から負のリテラルを削除します。

完了できない各セットは、この種の理由で失敗します。 Post の基準では、セット $S$ が 5 つのクラスのいずれにも含まれていないときに完全であるとしています。それらは、$f(0, \dots, 0) = 0$ の関数、$f(1, \dots, 1) = 1$ の関数、単調関数、$f(1 - a_1, \dots, 1 - a_n) = 1 - f(a_1, \dots, a_n)$ の関数、および $c_0 + c_1 a_1 + \dots + c_n a_n$ モジュロ 2 の形式の関数です。私たちはそれを証明しません。 @prop:bool-monotone-incomplete は 2 番目のクラスで、@exr:bool-iff-incomplete は最後のクラスを使用します。

::: check chk:bool-complete-sets
1. $p \to q$ は $\uparrow$ のみで表現します。
2. $\{\vee, \bot\}$ は機能的には完成していますか?各変数に 0 を与える代入を使用します。
3. $p \to q$の機能は単調ですか？
:::
