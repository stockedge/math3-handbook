---
title: 唯一無二の存在
---

The equation $2x + 1 = 7$ has a solution in $\mathbb{R}$, namely $x = 3$. It has more than that: it has exactly one solution. The equation $x^2 = 4$ also has a solution in $\mathbb{R}$, but it has two. Mathematics often needs to say "exactly one", for instance when it speaks of "the" solution of an equation or "the" largest element. @sec:for-all-there-exists の 2 つの量化子でそれが言えます。

::: definition def:unique-existence (唯一無二の存在)
$P(x)$ をドメイン $D$ の述語とします。 The statement $\exists! \, x \, P(x)$, read "there exists exactly one $x$ with $P(x)$", means
$$ \exists x \, \bigl( P(x) \wedge \forall y \, (P(y) \Rightarrow y = x) \bigr) . $$
It is true when the truth set of $P$ has exactly one object. We call this statement the **unique existence** of an $x$ with $P(x)$.
:::

::: lean def:unique-existence
:::

The definition has two parts. The witness $x$ has the property $P$, and each $y$ with the property $P$ is equal to $x$. So there is one object with the property, and no second one. @fig:quant-unique-point shows the three cases that can occur for a truth set: no object, exactly one object, and more than one.

::: figure fig:quant-unique-point {fig=f1-unique-point width=1}
Three predicates on the number line, with their truth sets marked. (a) $x^2 = -1$: no point, so $\exists$ and $\exists!$ fail. (b) $2x + 1 = 7$: exactly one point, so $\exists!$ holds. (c) $x^2 = 4$: two points, so $\exists$ holds and $\exists!$ fails.
:::

## 存在感と独自性

A proof of $\exists! \, x \, P(x)$ has two steps, and it is best to write them apart.

1. Existence: find an $a$ with $P(a)$.
2. Uniqueness: assume that $P(b)$ and $P(c)$ are both true, and prove that $b = c$.

The second step uses a second form of the definition: $\exists! \, x \, P(x)$ has the same truth value as
$$ \exists x \, P(x) \; \wedge \; \forall b \, \forall c \, \bigl( P(b) \wedge P(c) \Rightarrow b = c \bigr) . $$
最初の部分は、そのプロパティを持つオブジェクトが少なくとも 1 つあることを示しています。 The second part says that two objects with the property are always the same object, so there is at most one. You prove that the two forms agree in @exr:quant-unique-forms.

::: example ex:quant-unique-linear (まさに 1 つのソリューション)
$\exists! \, x \in \mathbb{R}, \; 2x + 1 = 7$ を証明します。

1. Existence: $x = 3$ gives $2 \cdot 3 + 1 = 7$.
2. Uniqueness: assume $2b + 1 = 7$ and $2c + 1 = 7$. Then $2b + 1 = 2c + 1$, so $2b = 2c$, and so $b = c$.

したがって、方程式には 1 つの実数解が存在します。
:::

::: example ex:quant-unique-domain (ドメインが再度決定します)
2 と $-2$ は 2 つの異なる解であるため、ステートメント $\exists! \, x \in \mathbb{R}, \; x^2 = 4$ は false です。 $\exists! \, x \in \mathbb{N}, \; x^2 = 4$ というステートメントは true です。存在：$2^2 = 4$。一意性: $b^2 = 4$ および $c^2 = 4$ と $b, c \ge 0$ の場合は、$(b - c)(b + c) = b^2 - c^2 = 0$。したがって、$b = c$ または $b + c = 0$、そして 2 番目のケースでは、どちらも負ではないため、$b = c = 0$ となります。
:::

## 正確に 1 つではありません

$\exists! \, x \, P(x)$ の否定は、2 番目の形式とこの章の規則に従います。それは、$P(x)$ を持つ $x$ が存在しないか、$P(b)$ および $P(c)$ を持つ 2 つの異なるオブジェクト $b \ne c$ が存在することを示しています。これらは、@fig:quant-unique-point のパネル (a) と (c) です。 So to show that an equation does not have exactly one solution, you show that it has no solution, or you find two.

存在のない独自性もよく言われます。 「$P(x)$ を持つ $x$ は最大 1 つあります」は、最初の部分 $\forall b \, \forall c, \; P(b) \wedge P(c) \Rightarrow b = c$ を除いた、2 番目の形式の 2 番目の部分です。パネル (a) のように、真理セットが空の場合は true です。

::: pitfall pit:quant-uniqueness-one-solution (独自性は二番目の例ではありません)
To prove uniqueness, it is not enough to check that a second guess fails. $x = 4$ は $2x + 1 = 7$ を解決しないということは、$x = 3.5$ や $x = \pi$ については何も言いません。値を仮定せずに 2 つの任意の解 $b$ および $c$ を取得し、$b = c$ を証明する必要があります。
:::

::: check chk:quant-unique
1. $\exists! \, x \in \mathbb{R}, \; 5x - 2 = 13$を証明してください。
2. $\exists! \, x \in \mathbb{Z}, \; x^2 < 1$は本当ですか?そして$\exists! \, x \in \mathbb{Z}, \; x^2 < 2$は？
3. $\exists! \, n \in \mathbb{N}, \; P(n)$ が偽であることが何を意味するかを言葉で書きなさい。
:::
