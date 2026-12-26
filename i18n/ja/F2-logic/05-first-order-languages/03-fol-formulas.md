---
title: 数式、自由変数と束縛変数
---

用語はオブジェクトに名前を付けます。数式はそれらについてのステートメントを作成します。最も単純な公式は、2 つの項が等しい、または項間に関係が成立することを示します。第 1 章の接続詞と 2 つの数量詞によって残りが構築されます。このセクションでは、式を定義し、各式を一方向でのみ読み取ることができることを証明し、式の変数を自由変数と束縛変数に分離します。

## 数式

::: definition def:fol-formula (一次式)
$\mathcal{L}$ を言語とします。 $\mathcal{L}$ の *原子式* は、次のいずれかの形式の文字列です。

1. $\bot$;
2. $\mathcal{L}$ の用語 $t_1$ および $t_2$ の場合は $= t_1 t_2$。
3. $R t_1 \cdots t_n$ は、$\mathcal{L}$ の $n$ 項関係記号 $R$ および $\mathcal{L}$ の項 $t_1, \dots, t_n$ です。

*式の構築シーケンス* は、文字列 $\sigma_1, \dots, \sigma_m$ の有限シーケンスであり、各 $\sigma_k$ はアトミックであり、バイナリ接続 $\circ$、$\forall x \, \sigma_i$、または $\exists x \, \sigma_i$ の場合は $\neg \sigma_i$、$(\sigma_i \circ \sigma_j)$、$i, j < k$ となります。 $\mathcal{L}$ の **1 次式**、または式は、式の構築シーケンスの最後の文字列です。
:::

::: lean def:fol-formula
:::

したがって、式は @def:plf-formula の命題式と同じように構築されますが、2 つの変更があります。原子式は、命題変数の代わりに、先頭に関係記号または $=$ を付けた項の文字列になりました。そして、2 つの新しいルールがあります。$\varphi$ が数式で、$x$ が変数の場合、$\forall x \, \varphi$ と $\exists x \, \varphi$ は数式です。 F1 (@def:universal-quantifier、@def:existential-quantifier) のように、量化子 $\forall x$ は「各 $x$ に対して」と読み取られ、$\exists x$ は「そのような $x$ がある」と読み取られます。 $\varphi$ で $x$ が発生しない場合も、$\forall x \, \varphi$ は $\varphi$ ごとの計算式となることに注意してください。

用語と同様に、原子の式も通常の表記法で書きます。$= t_1 t_2$ の場合は $t_1 = t_2$、$R t_1 \cdots t_n$ の場合は $R(t_1, \dots, t_n)$、文字ではない二項関係記号の場合は $t_1 < t_2$ です。第 1 章と同様に、最も外側の括弧は省略します。 $\neg$ または量化子の後の通常の表記法で原子式を括弧で囲み、$\neg (x = y)$ および $\forall x \, (x < y)$ と記述して、原子式がどこで終了するかが読者にわかるようにします。

::: example ex:fol-formulas (算術公式)
$\mathcal{L}_{\mathrm{ar}}$ では、公式文字列 $\forall x \, \exists y \, {<} x y$ は、構築シーケンス ${<} x y$、$\exists y \, {<} x y$、$\forall x \, \exists y \, {<} x y$ による式です。通常の表記では$\forall x \, \exists y \, (x < y)$となります。式
$$
\forall x \, \forall y \, (x \cdot y = 0 \to (x = 0 \vee y = 0))
$$
因子が $0$ の場合にのみ、積が $0$ であると言います。文字列 $x + y$、$\forall x$、$\exists 0 \, (0 = 0)$、および $S(x < y)$ は数式ではありません。 1 つ目は項、2 つ目は本体を持たず、3 つ目は定数記号を定量化し、4 つ目は関数記号を数式に適用します。
:::

## 数式の独特の読みやすさ

次のセクションの再帰による定義が意味をなすように、数式は一方向にのみ読み取る必要があります。証明では、原子式については用語の独自の可読性が使用され、残りについては直接帰納法が使用されます。

::: proposition prop:fol-formula-readability (数式の独特の読みやすさ)
1. 1 つの式が別の式の最初のセグメントである場合、2 つの式は等しいです。
2. 各式は、アトミック、$\neg \psi$、$(\psi \circ \chi)$、$\forall x \, \psi$、または $\exists x \, \psi$ のいずれかの形式になります。式 $\psi$ と $\chi$、結合型 $\circ$、変数 $x$ は式によって決定され、原子式の用語と記号も同様です。
:::

::: proof
1. $\varphi$ を $\psi$ の最初のセグメントとする。 $\varphi$ の長さ (短い方の文字列) に強い誘導を使用します。 2 つの文字列は同じ記号で始まり、最初の記号が定義に従って形式を決定します。

- $\bot$ の場合は、$\varphi = \psi = \bot$。
- 関係記号 $R$ の場合、$\varphi = R t_1 \cdots t_n$ と $\psi = R u_1 \cdots u_n$、$t_1$ と $u_1$ の一方が他方の初期セグメントになります。つまり、$t_1 = u_1$ by @cor:fol-term-no-prefix、そして同様に $t_2 = u_2$、最大 $t_n = u_n$ になります。つまり$\varphi = \psi$。記号$=$は$n = 2$の場合です。
- $\neg$ の場合、$\varphi = \neg \varphi'$ および $\psi = \neg \psi'$、$\varphi'$ は $\psi'$ の最初のセグメントであり、$\varphi$ よりも短いです。帰納仮説 $\varphi' = \psi'$ による。
- 量化子の場合、両方の文字列の 2 番目のシンボルは同じ変数 $x$ であり、引数は $\neg$ の場合と同じです。
- $($ の場合は、$\varphi = (\varphi_1 \circ \varphi_2)$ および $\psi = (\psi_1 \circ' \psi_2)$。 $\varphi_1$ と $\psi_1$ の一方は他方の初期セグメントであり、短い方は $\varphi$ よりも短くなります。帰納法仮説により、短い方の $\varphi_1 = \psi_1$ に適用されます。したがって、$\circ = \circ'$、および $\varphi_2 )$ は、$\psi_2 )$ の最初のセグメントです。次に、$\varphi_2$ と $\psi_2$ の一方は、前と同様に、他方の初期セグメントになります。

2. 最初の記号で形が決まります。パーツはパーツ 1 と同じ手順で決定されます。$(\varphi_1 \circ \varphi_2) = (\psi_1 \circ' \psi_2)$ の場合、$\varphi_1$ と $\psi_1$ の一方は他方の初期セグメントであるため、パーツ 1 では等しく、残りが続きます。
:::

したがって、各式には 1 つの形成ツリーがあり、式の再帰による定義は機能し、@thm:plf-recursion-formulas の証明が得られます。数式の部分式は、新しい句 $\operatorname{Sub}(\forall x \, \psi) = \{\forall x \, \psi\} \cup \operatorname{Sub}(\psi)$ を使用して @def:plf-subformula と同様に定義され、$\exists$ についても同様です。 *量化子の深さ* $\operatorname{qd}(\varphi)$ は、原子式の場合は $0$ であり、$\forall x \, \psi$ および $\exists x \, \psi$ の場合は $\operatorname{qd}(\psi) + 1$ であり、接続詞によって変更されません: $\operatorname{qd}(\neg \psi) = \operatorname{qd}(\psi)$ および $\operatorname{qd}((\psi \circ \chi)) = \max(\operatorname{qd}(\psi), \operatorname{qd}(\chi))$。数式の帰納法は、原子の場合からすべての数式に関する主張を証明し、各接続詞と各数量詞について 1 つのステップを実行します。

## 自由な出来事と束縛された出来事

$\forall x \, (x < y)$ では、変数 $x$ と $y$ が異なる役割を果たします。この式は、$y$ について何かを示しています。つまり、各要素が $y$ より下にあるということです。特定の $x$ については何も述べていませんが、$\forall z \, (z < y)$ も同じことを述べています。 F1 は、ここで $x$ を [[境界変数|境界変数]] と呼びました。数式では変数が何度も出現する可能性があり、同じ変数がある場所では結合され、別の場所では結合されない可能性があるため、変数ではなく出現を分類します。

::: definition def:fol-free-occurrence (自由な出来事と束縛された出来事)
数式 $\varphi$ 内で量化子 $\forall x$ または $\exists x$ が出現すると、$\varphi$ の部分式 $\forall x \, \psi$ または $\exists x \, \psi$ が開始され、$\psi$ がこの出現の *スコープ* になります。 $\varphi$ 内の変数 $x$ の出現は、同じ変数 $x$ を持つ $\varphi$ の部分式 $\forall x \, \psi$ または $\exists x \, \psi$ 内にある場合、*制限*されます。それ以外の場合は、**無料の発生**です。セット $\operatorname{FV}(\varphi)$ は、$\varphi$ 内で自由に出現する変数のセットです。
:::

この定義により、$\forall$ の直後の $x$ 自体がバインドされます。アトミック式には量化子がないため、$t$ を含むアトミック式では、用語 $t$ 内の $x$ の出現は自由です。セット $\operatorname{FV}$ には再帰があり、証明とプログラムで使用されます。

::: lemma lem:fol-free-variables (再帰による自由変数)
原子式の場合は、$\operatorname{FV}(\bot) = \varnothing$、$\operatorname{FV}(t_1 = t_2) = \operatorname{var}(t_1) \cup \operatorname{var}(t_2)$、および $\operatorname{FV}(R(t_1, \dots, t_n)) = \operatorname{var}(t_1) \cup \dots \cup \operatorname{var}(t_n)$。他の形式については、
$$
\operatorname{FV}(\neg \psi) = \operatorname{FV}(\psi), \quad \operatorname{FV}((\psi \circ \chi)) = \operatorname{FV}(\psi) \cup \operatorname{FV}(\chi), \quad \operatorname{FV}(\forall x \, \psi) = \operatorname{FV}(\exists x \, \psi) = \operatorname{FV}(\psi) \setminus \{x\} 。
$$
:::

::: proof
アトミック式には量化子がないため、その中で変数が出現するたびに自由になります。 $\neg \psi$ 自体以外の $\neg \psi$ の部分式は、$\psi$ の部分式であり、$\neg \psi$ は量化子なしで始まるため、$\psi$ の出現は、$\psi$ で空きであるのとまったく同じように、$\neg \psi$ でも空きになります。 $(\psi \circ \chi)$も同様です。 $\forall x \, \psi$ では、$x$ の各出現箇所は部分式 $\forall x \, \psi$ 内にあるため、バインドされています。変数 $y \neq x$ の出現は、$\forall x \, \psi$ の部分式 $\forall y \, \theta$ 内にありますが、これは、それが $\psi$ の部分式内にあるときとまったく同じです。
:::

::: definition def:fol-sentence (文)
**文**は、変数が自由に出現しない式、つまり、$\sigma$ と $\operatorname{FV}(\sigma) = \varnothing$ の式です。
:::

::: lean def:fol-sentence
:::

文 $\forall x \, \exists y \, (x < y)$ は、真か偽かを問わず、構造に関する主張を行っています。式 $\exists y \, (x < y)$ は要素 $x$ について主張しており、一部の要素では true ですが、他の要素では false です。このように、自由変数を含む式は F1 の述語として機能し、文はステートメントとして機能します。

::: example ex:fol-free-bound (フリー変数とバインド変数の両方)
$\varphi$ を $\{c, f, R\}$ 言語の $\forall x \, R(x, y) \to \exists y \, R(x, y)$ とします。 $\forall$ の後の最初の $x$ と、最初の部分の $R(x, y)$ 内の $x$ がバインドされます。最初の部分の $y$ は無料です。 2 番目の部分では、$\exists$ の後の $y$ と $R(x, y)$ の $y$ がバインドされ、$x$ はフリーになります。したがって、$\operatorname{FV}(\varphi) = \{x, y\}$ と両方の変数にもバインドされたオカレンスがあります。 @fig:fol-free-bound は各出現箇所をマークします。
:::

::: figure fig:fol-free-bound {fig=f2-fol-free-bound width=0.9}
数式 $\forall x \, R(x, y) \to \exists y \, R(x, y)$ とその変数の出現。アークは、バインドされた各オカレンスを、それをバインドする量化子に結合します。フリー オカレンス (最初の部分の $y$ と 2 番目の部分の $x$) にはアークがありません。
:::

@ex:fol-free-bound のような数式は合法ですが、読みにくいです。数式を記述するときは、各変数をフリーまたはバインドして使用し、各変数を 1 回バインドするようにします。 @prop:fol-renaming は、バインドされた変数はいつでも名前を変更できるため、コストがかからないことを示しています。

式 $\varphi$ に対して $\varphi(x_1, \dots, x_n)$ と書き、個別の変数 $x_1, \dots, x_n$ を持つ $\operatorname{FV}(\varphi) \subseteq \{x_1, \dots, x_n\}$ を示します。この表記は、各 $x_i$ が $\varphi$ 内で自由に発生すると主張するものではありません。パッケージ example/F2/fol では、関数 `FreeVars` は @lem:fol-free-variables の再帰によって $\operatorname{FV}(\varphi)$ を計算し、@ex:fol-free-bound の式に対して、最初の空き出現順にリスト $y, x$ を返します。

::: check chk:fol-formulas
1. $\forall x \, (R(x, c) \to \exists y \, \neg R(f(y), x))$ を正式な形式で書き、その部分式をリストします。
2. $\exists x \, (x < y) \wedge \forall y \, (y < x)$ の $\operatorname{FV}$ を検索し、$x$ および $y$ の各出現箇所をフリーまたはバウンドとしてマークします。
3. 次の文はどれですか: $\forall x \, (x = x)$、$\forall x \, (x = y)$、$\exists y \, \forall x \, (x = y)$、$0 < S(0)$?
:::
