---
title: ロビンソン算術とペアノ算術
---

このセクションでは言語を修正し、2 セットの公理を書き留めます。 1 つ目は、後継者、合計、積に関する事実の有限のリストです。 2 つ目は、各式に @sec:pa-two-kinds の帰納公理を追加します。

## 言語と標準モデル

::: definition def:pa-language (算数言語)
*算術言語* $\mathcal{L}_A$ には、定数シンボル $0$、単項関数シンボル $S$、2 つの二項関数シンボル $+$ および $\cdot$、および二項関係シンボル $<$ があります。
:::

::: lean def:pa-language
:::

これは、第 5 章の言語 $\mathcal{L}_{\mathrm{ar}}$ と第 8 章の $\mathcal{L}_A$ です。引数の間に $x + y$、$x \cdot y$、$x < y$ を書きます。$x < y \vee x = y$ の場合は $x \leq y$、$\neg (x = y)$ の場合は $x \neq y$ となります。

::: definition def:pa-standard-model (標準モデル)
**算術の標準モデル**は、ユニバース $\mathbb{N}$ を持つ $\mathcal{L}_A$ 構造 $\mathfrak{N} = (\mathbb{N}, 0, S, +, \cdot, <)$ です。ここで、$0$ は数値 $0$、$S(n) = n + 1$、および $+$、$\cdot$、$<$ には通常の意味があります。その理論 $\operatorname{Th}(\mathfrak{N})$ は *真の算術* と呼ばれます。
:::

::: lean def:pa-standard-model
:::

::: definition def:pa-numeral (数字)
各 $n \in \mathbb{N}$ の **数字** $\bar{n}$ は、再帰によって定義される閉じた項です: $\bar{0} = 0$ および $\overline{n + 1} = S(\bar{n})$。
:::

::: lean def:pa-numeral
:::

したがって、$\bar{3}$ は $S(S(S(0)))$ になります。 $\mathfrak{N}$ では、$n$ の帰納法により、$\bar{n}$ の値は $n$ になります。別の構造 $\mathfrak{M}$ では、値 $\bar{n}^{\mathfrak{M}}$ は、$S^{\mathfrak{M}}$ の $n$ ステップによって $0^{\mathfrak{M}}$ から到達する要素です。

## ロビンソン算術

::: definition def:pa-robinson (ロビンソン算術)
**ロビンソン算術** $\mathsf{Q}$ は、これら 8 つの公式の普遍閉包のセットです。

|名前 |公理 |
|---|---|
| Q1 | $S(x) \neq 0$ |
| Q2 | $S(x) = S(y) \to x = y$ |
| Q3 | $x \neq 0 \to \exists y \, (x = S(y))$ |
| Q4 | $x + 0 = x$ |
| Q5 | $x + S(y) = S(x + y)$ |
| Q6 | $x \cdot 0 = 0$ |
| Q7 | $x \cdot S(y) = x \cdot y + x$ |
| Q8 | $x < y \leftrightarrow \exists z \, (x + S(z) = y)$ |
:::

::: lean def:pa-robinson
:::

公理 Q1 から Q7 は R.M. ロビンソンのものです。私たちの言語には記号 $<$ があるため、Q8 は合計からの順序を定義します。 $\mathfrak{N}$ では各公理が真になります。 Q4 から Q7 は、第 7 章 F1 の和と積の帰納的定義です。

$\mathsf{Q} \vdash \sigma$ を証明するために、$\mathsf{Q}$ の各モデルが $\sigma$ を満たすことを示します。次に、$\mathsf{Q} \models \sigma$、@cor:henk-strong-completenessによる$\mathsf{Q} \vdash \sigma$。証明では、モデルの要素に言語の用語で名前を付け、モデル内の値として $0$、$S$、$+$、$\cdot$、$<$ と書きます。この章全体でこの方法を使用します。

::: proposition prop:pa-numerals (Qは数値を使って計算します)
すべての $n, m \in \mathbb{N}$:

1. $\mathsf{Q} \vdash \bar{n} + \bar{m} = \overline{n + m}$ および $\mathsf{Q} \vdash \bar{n} \cdot \bar{m} = \overline{n m}$;
2. $n \neq m$の場合は$\mathsf{Q} \vdash \bar{n} \neq \bar{m}$。
3. $\mathsf{Q} \vdash \neg (x < 0)$ および $\mathsf{Q} \vdash x < S(y) \leftrightarrow (x < y \vee x = y)$;したがって、$n \geq 1$、$\mathsf{Q} \vdash x < \bar{n} \leftrightarrow (x = \bar{0} \vee x = \bar{1} \vee \dots \vee x = \overline{n - 1})$の場合。
4. $n < m$ の場合は $\mathsf{Q} \vdash \bar{n} < \bar{m}$、$n \geq m$ の場合は $\mathsf{Q} \vdash \neg (\bar{n} < \bar{m})$。
:::

::: proof
$\mathfrak{M}$ を $\mathsf{Q}$ のモデルとします。以下の各帰納法は、理論の範囲外で、$\mathbb{N}$ の番号 $m$ または $n$ に基づいています。理論 $\mathsf{Q}$ には帰納公理がありません。

1. $m = 0$、$\bar{n} + \bar{0} = \bar{n}$の場合はQ4まで。ステップとしては、Q5 と帰納仮説による $\bar{n} + \overline{m + 1} = \bar{n} + S(\bar{m}) = S(\bar{n} + \bar{m}) = S(\overline{n + m}) = \overline{n + m + 1}$ です。積、Q6 の $\bar{n} \cdot \bar{0} = 0$、Q7 の $\bar{n} \cdot S(\bar{m}) = \bar{n} \cdot \bar{m} + \bar{n} = \overline{n m} + \bar{n} = \overline{n m + n}$、仮説と合計の部分。
2. $n < m$ とし、$n$ で誘導を使用します。 $n = 0$ の場合、Q1 までに $\bar{m} = S(\overline{m - 1}) \neq 0$。 $n \geq 1$ と $\bar{n} = \bar{m}$ の場合、仮説に反して、Q2 までに $S(\overline{n - 1}) = S(\overline{m - 1})$、つまり $\overline{n - 1} = \overline{m - 1}$ になります。
3. Q8 では、$x < 0$ は、一部の $z$ では $x + S(z) = 0$ を意味します。しかし、Q5とQ1までに$x + S(z) = S(x + z) \neq 0$。次に、$x < S(y)$は、Q2までに一部の$z$、つまり$S(x + z) = S(y)$、つまり$x + z = y$の$x + S(z) = S(y)$を意味します。第 3 四半期までに、$z = 0$ または $z = S(w)$。 $z = 0$の場合、Q4までに$x = y$。 $z = S(w)$なら$x + S(w) = y$、つまり$x < y$。逆は同じステップを逆方向に実行します。最後の主張は、$n$ の帰納法によって続きます。
4. $n < m$ の場合、$\bar{n}$ は、$\bar{m}$ のパート 3 のリストにある用語の 1 つです。 $n \geq m$ と $\bar{n} < \bar{m}$ の場合、パート 2 に対して、パート 3 による一部の $k < m \leq n$ の $\bar{n} = \bar{k}$。
:::

したがって、$\mathsf{Q}$ は変数なしで各文を決定します。このような文は閉じた用語を比較します。パート 1 では、各閉じた項は $\mathsf{Q}$ の数値に等しく、パート 2 とパート 4 で比較を決定します。 @sec:pa-proves は、これを有界数量詞を含む文に拡張します。

## Q が証明しないこと

$\mathsf{Q}$ は、特定の数字に関する事実を証明します。 $x + y = y + x$ などの一般法則を証明するものではありません。これを確認するために、法則が失敗するモデルを構築します。

::: proposition prop:pa-q-not-commutative (加算が可換でない Q のモデル)
$\mathsf{Q} \nvdash \forall x \, \forall y \, (x + y = y + x)$。
:::

::: proof
$M = \mathbb{N} \cup \{a, b\}$ に 2 つの新しい要素 $a$ および $b$ を加えます。 $a$ および $b$ を *新規* と呼びます。 $\mathfrak{M}$ の動作を次のように定義します。 $\mathbb{N}$ では通常のものです。 $S(a) = a$ と $S(b) = b$ にしましょう。合計は、$y$が新品の場合は$x + y = y$、$x$が新品の場合は$x + n = x$、$n \in \mathbb{N}$となります。商品は、$x$が新品の場合は$x \cdot 0 = 0$、$x \cdot n = x$、$y$が新品の場合は$n \geq 1$、$0 \cdot y = 0$、$n \cdot y = y$、$x$、$y$が新品の場合は$n \geq 1$、$x \cdot y = x$となります。 Q8で$<$を定義します。

Q1、Q2、Q3 は次のとおりです。$S$ は単射的であり、$0$ は $S$、$a = S(a)$、$b = S(b)$ の値ではありません。 Q4 は各 $x$ に当てはまります。 Q5 の場合、$y$ が新しい場合、$S(y) = y$ であるため、両側は $y$ に等しくなります。 $y \in \mathbb{N}$ と $x$ が新しい場合、両側は $x$ に等しくなります。 $\mathbb{N}$ では、Q5 が通常の法則です。 Q6とQ7のチェックも同様です。たとえば、新しい $x$ と $y$、$x \cdot S(y) = x \cdot y = x$ と $x \cdot y + x = x + x = x$ の場合です。ということで$\mathfrak{M} \models \mathsf{Q}$。ただし、$a + b = b$と$b + a = a$。したがって、$\mathfrak{M}$ は $\forall x \, \forall y \, (x + y = y + x)$ を満たさず、健全性 (@thm:fnd-soundness) によって、$\mathsf{Q}$ はそれを証明しません。
:::

@fig:pa-q-countermodel はこの構造を示しています。同じモデルは、$a + S(a) = a$ 以来、$\mathsf{Q}$ は $S(x) \neq x$ も $\neg (x < x)$ も証明しないことを示しています。

::: figure fig:pa-q-countermodel {fig=f2-pa-q-countermodel width=0.95}
@prop:pa-q-not-commutativeの$\mathsf{Q}$のモデル。番号 $0, 1, 2, \dots$ とその後継の矢印、および 2 つの新しいポイント $a$ と $b$ は、それぞれ独自の後継です。表では、新しいポイントの $x + y$ が示されています。右側の新しい要素が優先され、新しい要素に追加された番号は変更されません。つまり、$a + b = b$の間、$b + a = a$です。
:::

## ペアノ算術

::: definition def:pa-induction-schema (誘導スキーマ)
$\mathcal{L}_A$の式を$\varphi(x, y_1, \dots, y_m)$とする。その *帰納公理* $\mathrm{I}_\varphi$ は次の文です
$$ \forall y_1 \cdots \forall y_m \, \Bigl( \bigl( \varphi(0, \bar{y}) \wedge \forall x \, (\varphi(x, \bar{y}) \to \varphi(S(x), \bar{y})) \bigr) \to \forall x \, \varphi(x, \bar{y}) \Bigr) , $$
ここで、$\bar{y}$ は $y_1, \dots, y_m$ を表します。 **帰納スキーマ** は、すべての式 $\varphi$ に対する文 $\mathrm{I}_\varphi$ のセットです。
:::

::: lean def:pa-induction-schema
:::

式ごとに 1 つの公理を含む、1 つの形状の公理のセットは **公理スキーマ** です。帰納スキーマは無限ですが、プログラムはそのメンバーをリストし、指定された文がそのメンバーの 1 つであるかどうかを判断できます。 @fig:pa-induction-schema は最初のメンバーをリストします。変数 $y_j$ はパラメータです。モデル $\mathfrak{M}$ では、公理 $\mathrm{I}_\varphi$ は、$M$ のパラメーターを持つ $\varphi$ によって定義された各セットが、$0$ を含み、$S$ の下で閉じられている場合、すべて $M$ であることを示します。

::: figure fig:pa-induction-schema {fig=f2-pa-induction-schema width=0.95}
公理の列としての帰納スキーマ (式 $\varphi$ ごとに 1 つ)。各公理は、その式が定義する集合をカバーします。この列は永遠に続きますが、モデルのサブセットのうちの点として描かれた定義可能なセットにのみ到達します。
:::

::: definition def:pa-peano-arithmetic (ペアノ算術)
**ペアノ算術** $\mathsf{PA}$ は、$\mathsf{Q}$ の公理と帰納スキーマから構成される文のセットです。
:::

::: lean def:pa-peano-arithmetic
:::

$\mathsf{PA}$ の各公理は $\mathfrak{N}$ にも当てはまります。$\mathbb{N}$ はすべての部分集合に対して帰納法を満たすため、各 $\mathrm{I}_\varphi$ は成立します。したがって、$\mathfrak{N} \models \mathsf{PA}$ と $\mathsf{PA}$ は一貫しています (@cor:fnd-consistent-if-model)。第 9 章と同様、$\operatorname{Cn}(\mathsf{PA})$ は $\mathsf{PA}$ から導出される文のセットです。 $\operatorname{Th}(\mathfrak{N})$に含まれています。第 11 章では、2 つのセットが異なることを示します。

::: check chk:pa-axioms
1. $\mathsf{Q}$ の公理を使用して $\bar{1} + \bar{1} = \bar{2}$ を導出し、各ステップで公理に名前を付けます。
2. $\mathsf{Q}$ のどの公理が $(\mathbb{Z}, 0, x \mapsto x + 1, +, \cdot, <)$ で失敗しますか? Q8でも注文は出ますか？
3. $\varphi(x, y)$ が $y + x = x + y$ に等しいという帰納法理 $\mathrm{I}_\varphi$ を書きます。モデル内のどの集合について話しているのでしょうか?
:::
