---
title: 数量化されたステートメントの否定
---

教師は「生徒は全員テストに合格しました。」と言いました。これが真実ではないことはご存知でしょう。何を知っていますか?すべての生徒が失敗したわけではありません。あなたが知っているのは、少なくとも 1 人の学生が合格しなかったことだけです。 「全員が合格した」の否定は「一部の生徒が不合格だった」です。同様に、「ある生徒が満点をとった」の否定は、「ある生徒が満点をとらなかった」ではありません。それは、「満点をとった生徒がいない」、つまり「すべての生徒が満点未満しか取れなかった」ということです。

したがって、数量詞の前にある「not」は、「すべての場合」を「存在する」に、「存在する」を「すべての場合」に変更し、述語の内側に移動します。記号のルールは次のとおりです。

::: proposition prop:negate-forall (「みんなのために」の否定)
$P(x)$ をドメイン $D$ の述語とします。この場合、$\neg \, \forall x \, P(x)$ と $\exists x \, \neg P(x)$ は同じ真理値を持ちます。
:::

::: proof
$D$ の少なくとも 1 つのオブジェクト $a$ に対して $P(a)$ が false である場合、ステートメント $\forall x \, P(x)$ は正確に false になります。これは、少なくとも 1 つの $a$ に対して $\neg P(a)$ が真である場合、つまり $\exists x \, \neg P(x)$ の意味に当てはまります。
:::

::: lean prop:negate-forall
:::

::: proposition prop:negate-exists (「存在する」の否定)
$P(x)$ をドメイン $D$ の述語とします。この場合、$\neg \, \exists x \, P(x)$ と $\forall x \, \neg P(x)$ は同じ真理値を持ちます。
:::

::: proof
$P(a)$ が true の $D$ のオブジェクト $a$ が存在しない場合、ステートメント $\exists x \, P(x)$ はまさに false になります。これは、$P(a)$ が各 $a$ に対して false である場合、つまり、$\neg P(a)$ が各 $a$ に対して true である場合に当てはまります。これが$\forall x \, \neg P(x)$の意味です。
:::

ドメイン 1、2、3 における 2 つの命題は、ド モルガンの法則 @prop:de-morgan-logic です。
$$ \neg \bigl( P(1) \wedge P(2) \wedge P(3) \bigr) \equiv \neg P(1) \vee \neg P(2) \vee \neg P(3) , $$
「and」と「or」を入れ替えても同様です。したがって、スワップ ルールは、長い「and」と長い「or」に関するド モルガンの法則です。 @fig:quant-negation-swap は、各量化子を通過して、左から右への記号 $\neg$ の移動として描画します。各ステップで量化子が変わります。

::: figure fig:quant-negation-swap {fig=f1-negation-swap width=0.9}
スワップルール。符号 $\neg$ は、一度に 1 つの量化子を越えて右に移動し、通過する各量化子が変化します。$\forall$ は $\exists$ になり、$\exists$ は $\forall$ になります。最後に、記号は述語の前に立っています。
:::

## 言葉の否定

否定は読める場合にのみ役に立ちます。 Push the "not" as far in as it goes, and then say the result in plain words.

::: example ex:quant-negate-words (数値に関するステートメントの否定)
1. 「それぞれの素数は奇数です。」シンボル: $\forall n, \; n \text{ prime} \Rightarrow n \text{ odd}$。否定は$\exists n, \; \neg(n \text{ prime} \Rightarrow n \text{ odd})$です。 By @ex:stmt-negate-implication, the negation of an implication is "the hypothesis and not the conclusion". So the negation is $\exists n, \; n \text{ prime} \wedge n \text{ even}$: "some prime number is even".この否定は真実であり、2 はその証人です。したがって、最初のステートメントは誤りです。
2. 「最大の自然数があります。」シンボル: $\exists m \in \mathbb{N}, \; \forall n \in \mathbb{N}, \; n \le m$。 The negation is $\forall m \in \mathbb{N}, \; \exists n \in \mathbb{N}, \; n > m$: "for each natural number there is a larger one". The negation is true: for each $m$, the number $m + 1$ is larger.
3. "Each real number $x > 0$ has a square root in $\mathbb{Q}$." The negation is "some real number $x > 0$ has no square root in $\mathbb{Q}$".第 3 章では、$x = 2$ がそのような数値であることを証明します。
:::

In item 2 the sign $\neg$ passed two quantifiers, and both changed. That is the general rule: one swap for each quantifier. The predicate at the end is negated too, and with it each inequality: the negation of $n \le m$ is $n > m$.

## 状態はそのままです

With a condition, such as in $\forall x > 0, \; P(x)$, the swap rule acts on the quantifier and on the predicate, but not on the condition.ステートメント $\forall x > 0, \; P(x)$ は $\forall x, \; x > 0 \Rightarrow P(x)$ を意味します。その否定は $\exists x, \; x > 0 \wedge \neg P(x)$、つまり $\exists x > 0, \; \neg P(x)$ です。 In the same way, the negation of $\exists x > 0, \; P(x)$ is $\forall x > 0, \; \neg P(x)$.

::: pitfall pit:quant-negate-condition (条件を否定しないでください)
The negation of "for each $\varepsilon > 0$, $P(\varepsilon)$" is "for some $\varepsilon > 0$, not $P(\varepsilon)$".それは「$P(\varepsilon)$ではなく、一部の$\varepsilon \le 0$向け」ではありません。 The condition $\varepsilon > 0$ tells you where the letter lives, and the negation does not move the letter to a new place.
:::

::: pitfall pit:quant-not-all (Not all is not none)
"Not all of the answers are right" is the negation of "all of the answers are right".これは、少なくとも 1 つの答えが間違っていることを意味します。 It does not mean that all of the answers are wrong. Everyday English blurs this: "all that glitters is not gold" means "not all that glitters is gold". In mathematics, write the "not" where it belongs, before or after the quantifier.
:::

::: check chk:quant-negation
1. Negate each statement, and push the "not" in as far as it goes. (a) $\forall x \in \mathbb{R}, \; x^2 > 0$。 (b) $\exists n \in \mathbb{N}, \; n^2 = 2n$。 (c) $\forall x > 0, \; \exists y > 0, \; y < x$。
2. Which statement of question 1 is true, its negation or the statement itself?証人か反例を挙げてください。
3. Negate "each student in the class has read at least one book by Tolstoy", in plain words.
:::
