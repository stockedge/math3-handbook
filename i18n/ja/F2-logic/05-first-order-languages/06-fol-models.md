---
title: モデル、妥当性、および結果
---

満足とは、1 つの構造が 1 つの公式を真にするときです。このセクションでは、第 1 章で命題論理について持っていた概念、つまり満足のいく代入の代わりにモデル、トートロジーの代わりに有効な式、および結果に変換します。また、文のセットが順序や等価関係などの構造のクラスをどのように記述するかも示します。

## モデルとその結果

::: definition def:fol-model (モデル)
$\Gamma$ を言語 $\mathcal{L}$ の文の集合とする。 $\mathcal{L}$ 構造の $\mathfrak{A}$ は、$\Gamma$ の **モデル** であり、各 $\sigma \in \Gamma$ の $\mathfrak{A} \models \sigma$ の場合、$\mathfrak{A} \models \Gamma$ と書かれます。セットの$\Gamma$はモデルがあれば「満足」です。
:::

::: lean def:fol-model
:::

公理は文として書かれ、そのモデルはそれに従う構造です。自由変数を含む数式 $\varphi$ の場合、各代入が $\varphi$ を満たす場合は、$\mathfrak{A} \models \varphi$ とも書きます。 $\operatorname{FV}(\varphi) = \{x_1, \dots, x_n\}$ の場合、これは $\mathfrak{A} \models \forall x_1 \cdots \forall x_n \, \varphi$ のときに正確に当てはまります。そのため、公理の自由変数は、代数の法則の通常のステートメント $x + y = y + x$ のように、普遍的に数量化されたものとして読み取られます。

::: definition def:fol-consequence (結果と妥当性)
$\Gamma$ を一連の式、$\varphi$ を $\mathcal{L}$ の式とする。次に、$\varphi$ は、$\Gamma$ の *結果* であり、$\Gamma \models \varphi$ と書きます。各 $\mathcal{L}$ 構造が $\mathfrak{A}$ で、各割り当てが $\mathfrak{A}$ の $s$ である場合、各 $\gamma \in \Gamma$ が $\mathfrak{A} \models \gamma[s]$ の場合は、$\mathfrak{A} \models \varphi[s]$ になります。 $\varnothing \models \varphi$ の場合、つまり各構造が各割り当ての下で $\varphi$ を満たす場合、$\models \varphi$ と書かれた式 $\varphi$ は **有効** です。 2 つの式 $\varphi$ と $\psi$ は、$\varphi \models \psi$ と $\psi \models \varphi$ の場合、*論理的に同等*です。
:::

::: lean def:fol-consequence
:::

文の場合、$\Gamma \models \sigma$ は次のように言います: $\Gamma$ の各モデルは $\sigma$ のモデルです。 $\models$ という表記には 3 つの用途があります。左側に構造がある $\mathfrak{A} \models \varphi[s]$、左側に一連の式がある $\Gamma \models \varphi$、左側に何もない $\models \varphi$ です。左側にあるものがそれらを区別します。有効な式はトートロジーの役割を果たし、論理的等価性は F1 の [[論理的等価性|論理的等価性]] を量化子を含む式に拡張します。

@prop:plf-consequence-unsat と @prop:plf-semantic-deduction の証明は、真理の代入の代わりに構造と代入を使用して、一語一語機能します。したがって、$\Gamma \models \varphi$ は、$\Gamma \cup \{\neg \varphi\}$ を満たす構造と割り当てがない場合に正確に成立し、$\Gamma \cup \{\varphi\} \models \psi$ は $\Gamma \models \varphi \to \psi$ の場合に正確に成立します。 $\Gamma \not\models \varphi$ を示すために、*カウンターモデル*、つまり $\varphi$ ではなく $\Gamma$ を満たす構造と割り当てを与えます。

## 公理とそのモデル

以下にいくつかの公理を示します。それらを自由変数で記述し、普遍的に定量化されたものとして読み取ります。

1. 言語 $\{<\}$ における厳密な順序の公理: 無反射性 $\neg (x < x)$ と推移性 $(x < y \wedge y < z) \to x < z$。 *厳密な合計順序*には三分法、$(x < y \vee x = y) \vee y < x$ もあり、*密な順序*には $x < y \to \exists z \, (x < z \wedge z < y)$ もあります。
2. $\{E\}$ 言語における同値関係の公理: $E(x, x)$、$E(x, y) \to E(y, x)$、および $(E(x, y) \wedge E(y, z)) \to E(x, z)$。
3. 言語 $\{e, \cdot\}$ での群の公理: $(x \cdot y) \cdot z = x \cdot (y \cdot z)$、$x \cdot e = x \wedge e \cdot x = x$、および $\exists y \, (x \cdot y = e \wedge y \cdot x = e)$。

1セット目のモデルはまさに厳命オーダー。 2 番目のモデルは、まさに @def:equivalence-relation の意味で同値関係のあるセットです。 3番目のモデルはまさにグループです。公理のみを使用する厳密な順序に関する定理は、公理の結果です。たとえば、厳密な順序の公理は結果 $x < y \to \neg (y < x)$ を持ちます。モデル内の $a < b$ と $b < a$ の場合、非再帰性が禁止する推移性により $a < a$ になります。

結果として、厳密な順序の公理には三分法は存在しません。カウンターモデルは、空の関係を持つ宇宙 $\{0, 1\}$ です。これは無反射かつ推移的であり、$0$ と $1$ は比較できません。これは、ある公理が他の公理に従わないことを示す一般的な方法です。つまり、公理が失敗する他の公理のモデルを与えます。

## 有効な数式

::: proposition prop:fol-valid-examples (いくつかの有効な式)
すべての式 $\varphi$ および $\psi$、各変数 $x$ および $y$、および各項 $t$ について、次の式が有効です。

1. 各式は、各 $p_i$ を式 $\varphi_i$ に置き換えることにより、トートロジー $\theta(p_1, \dots, p_n)$ から取得されます。
2. $\forall x \, \varphi \to \exists x \, \varphi$;
3. $\neg \forall x \, \varphi \leftrightarrow \exists x \, \neg \varphi$ および $\neg \exists x \, \varphi \leftrightarrow \forall x \, \neg \varphi$;
4. $\exists x \, \forall y \, \varphi \to \forall y \, \exists x \, \varphi$;
5. $\forall x \, (\varphi \to \psi) \to (\forall x \, \varphi \to \forall x \, \psi)$;
6. $\varphi \to \forall x \, \varphi$、$x \notin \operatorname{FV}(\varphi)$の場合。
7. $t = t$。
:::

::: proof
構造体 $\mathfrak{A}$ と割り当て $s$ を修正します。

1. $\mathfrak{A} \models \varphi_i[s]$ の場合は $v(p_i) = 1$、それ以外の場合は $v(p_i) = 0$ によって真理の割り当て $v$ を定義します。 $\theta$ の帰納法は、@lem:plf-substitution-values と同様に、$\overline{v}(\theta) = 1$ のときに、$\mathfrak{A}$ が $s$ で置き換えられた式を正確に満たすことを示します。 $\theta$ はトートロジーなので、$\overline{v}(\theta) = 1$ になります。
2. 各 $a \in A$ の $\mathfrak{A} \models \varphi[s(x \mid a)]$ の場合、$A$ は空ではないため、一部の $a$ についても同様です。
3. @def:fol-satisfaction の条項 4、6、および 7 は、最初の式を「各 $a$ ではなく、$\varphi$ は $s(x \mid a)$ の下で成り立つ」に変え、2 番目の式は「一部の $a$ については、$\varphi$ は $s(x \mid a)$ の下で失敗する」に変えます。これらは、F1 (@prop:negate-forall) の否定則により同じです。 2番目の式は@prop:negate-existsと同じです。
4. これは、$a$ および $b$ の述語「$\mathfrak{A} \models \varphi[s(x \mid a)(y \mid b)]$」に適用される、F1 の @prop:exists-forall-implies-forall-exists です。
5. $\mathfrak{A}$ が $s$ の下で $\forall x \, (\varphi \to \psi)$ および $\forall x \, \varphi$ を満たすとします。各 $a$ では、$\varphi \to \psi$ と $\varphi$ の両方が $s(x \mid a)$ の下で保持されるため、$\psi$ は $s(x \mid a)$ の下で保持されます。
6. $\mathfrak{A} \models \varphi[s]$ の場合、$s$ と $s(x \mid a)$ は $\operatorname{FV}(\varphi)$ に同意するため、@thm:fol-coincidence によって $a$ ごとに $\mathfrak{A} \models \varphi[s(x \mid a)]$ になります。
7. $t^{\mathfrak{A}}[s] = t^{\mathfrak{A}}[s]$。
:::

パート 1 の式は *トートロジー* です。その有効性は命題論理から来ており、量化子に関する事実は必要ありません。たとえば、$\forall x \, R(x) \vee \neg \forall x \, R(x)$ はトートロジーであり、$p \vee \neg p$ と $\forall x \, R(x)$ の $p$ のインスタンスです。式 $\forall x \, R(x) \to R(c)$ は、@cor:fol-instance によれば有効ですが、トートロジーではありません。命題形式のインスタンス $p \to q$ はトートロジーではありません。

パート 4 の逆は無効です。空の言語では、$\forall y \, \exists x \, (x = y)$ は各構造で、証人 $x = y$ とともに true であり、$\exists x \, \forall y \, (x = y)$ は 1 つの要素を持つ構造でのみ true です。したがって、2 つの要素を含む構造は、$\forall y \, \exists x \, (x = y) \to \exists x \, \forall y \, (x = y)$ の対抗モデルになります。パート 6 には副条件が必要です。$x = c \to \forall x \, (x = c)$ は、$s(x) = c^{\mathfrak{A}}$ による代入の下で、2 つの要素を含む構造内で失敗します。

## 要素のカウント

空の言語でも要素の数について話すことができます。 $n \geq 1$の場合は
$$
\lambda_n = \exists x_1 \, \exists x_2 \cdots \exists x_n \bigwedge_{1 \leq i < j \leq n} \neg (x_i = x_j) ,
$$
ここで、大きな結合は、左にグループ化された $\binom{n}{2}$ 式 $\neg (x_i = x_j)$ と $\lambda_1 = \exists x_1 \, \neg \bot$ の結合です。

::: proposition prop:fol-at-least-n (文章で数える)
各構造 $\mathfrak{A}$ および各 $n \geq 1$ について:

1. $A$ に少なくとも $n$ 要素がある場合に限り、$\mathfrak{A} \models \lambda_n$。
2. $A$ に正確に $n$ 要素がある場合に限り、$\mathfrak{A} \models \lambda_n \wedge \neg \lambda_{n + 1}$。
3. $\mathfrak{A}$ は、$A$ が無限である場合に限り、$\{\lambda_n : n \geq 1\}$ のモデルになります。
:::

::: proof
@def:fol-satisfactionの第7項により、$n$回、各$\neg (x_i = x_j)$を満たす$a_1, \dots, a_n \in A$がある場合は$\mathfrak{A} \models \lambda_n$、つまり$i < j$の場合は$a_i \neq a_j$が適用されます。このような要素は、$A$ に少なくとも $n$ 要素がある場合に正確に存在します。パート 2 とパート 3 はパート 1 の続きです。
:::

::: lean prop:fol-at-least-n
:::

したがって、「宇宙には正確に $n$ 個の要素がある」および「宇宙は無限である」は、1 次論理、つまり 1 つ目は 1 つの文で、2 つ目は無限の文の集合で言えます。第 8 章は、「宇宙は有限である」ということは、いかなる文章によっても言えないことを示しています。

関係記号を含む文は、より細かいクラスを切り出します。宇宙 $\{0, 1, \dots, n - 1\}$ では、厳密な合計順序の公理のモデルは、最小から最大までの要素のリストごとに 1 つずつ、厳密な合計順序 $n!$ です。 Examples/F2/fol の関数 `CountModels` は、$n$ 要素の各リレーションに対して @alg:fol-eval を実行し、$n = 1, \dots, 5$ の $1$、$2$、$6$、$24$、および $120$ モデルをカウントします。 $n = 5$ の場合、$(a, a)$ のペアとの関係がスキップされ、無反射性が失われます。 @exr:fol-count-models は他の公理のモデルも同様にカウントします。

::: check chk:fol-models
1. $\forall x \, \exists y \, R(x, y) \to \exists y \, \forall x \, R(x, y)$ に対抗モデルを与えてください。
2. $\exists x \, (R(x) \to \forall y \, R(y))$は有効ですか? (ケースを試してみてください。一部の要素が $R$ 失敗するか、どれも失敗しません。)
3. 要素が 2 つまでの構造に正確に当てはまる空の言語の文を書きます。
:::
