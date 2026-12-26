---
title: Injective, surjective and bijective functions
---

In a class of 30 students, each student has a seat. Do two students share a seat? Is each seat taken? The first question asks whether the function "student to seat" is injective, and the second asks whether it is surjective. This section defines the two properties, shows how to prove them, and proves that composition keeps them.

## Injective functions

::: definition def:injective (Injective function)
A function $f \colon A \to B$ is **injective** if different elements of $A$ have different values: for all $a, a' \in A$,
$$ f(a) = f(a') \implies a = a' . $$
An injective function is also called an injection, or a one-to-one function.
:::

The definition uses the contrapositive of "if $a \neq a'$ then $f(a) \neq f(a')$". The two forms say the same thing, by Chapter 3, but the form with equations is easier to use. It gives a template for a proof.

- To prove that $f$ is injective: let $a, a' \in A$ with $f(a) = f(a')$, and deduce $a = a'$.
- To prove that $f$ is not injective: find two elements $a \neq a'$ with $f(a) = f(a')$.

In an arrow diagram, $f$ is injective when no element of $B$ receives two arrows.

::: example ex:fun-injective-linear (A linear function is injective)
$f \colon \mathbb{R} \to \mathbb{R}$、$f(x) = 3x + 2$とします。 $x, x' \in \mathbb{R}$を$f(x) = f(x')$にしましょう。次に、$3x + 2 = 3x' + 2$、つまり $3x = 3x'$、つまり $x = x'$ となります。したがって、$f$ は単射法です。
:::

::: example ex:fun-square-not-injective (二乗法は実数に対して単射的ではありません)
$g \colon \mathbb{R} \to \mathbb{R}$、$g(x) = x^2$とします。次に、$g(-1) = g(1) = 1$ と $-1 \neq 1$ なので、$g$ は単射ではありません。ただし、関数 $h \colon [0, \infty) \to \mathbb{R}$、$h(x) = x^2$ は単射関数です。 $x, x' \geq 0$ と $x^2 = x'^2$ の場合は、$0 = x^2 - x'^2 = (x - x')(x + x')$。したがって、$x = x'$ または $x + x' = 0$、そして 2 番目のケースでは、両方の数値が少なくとも 0 であるため、$x = x' = 0$ になります。
:::

2 番目の例は、ドメインが重要であることを示しています。同じ式で、より小さな領域での単射関数が得られます。

## 全射関数

::: definition def:surjective (全射関数)
関数 $f \colon A \to B$ は、$B$ の各要素が $f$ の値である場合、**全射的**です。各 $b \in B$ には、$f(a) = b$ を持つ $a \in A$ があります。つまり、$f(A)$ の範囲は $B$ のすべてです。全射関数は、全射、または $B$ 上の関数とも呼ばれます。
:::

このステートメントは「すべての $b$ に対して $a$ が存在する」という形式になっており、第 2 章ではそのようなステートメントを証明する方法を説明します。

- $f$ が全射であることを証明するには、任意の $b \in B$ を取得し、$f(a) = b$ を使用して $a \in A$ を見つけます。多くの場合、$a$ に対して方程式 $f(a) = b$ を解くことで $a$ を見つけ、この $a$ が $A$ 内にあり、機能することを確認します。
- $f$ が全射的ではないことを証明するには、すべての $a \in A$ に対して $f(a) \neq b$ となる $b \in B$ を 1 つ見つけます。

アローダイアグラムでは、$B$ の各要素に少なくとも 1 つの矢印がある場合、$f$ は全射的になります。

::: example ex:fun-surjective-linear (入力に対する解決)
再び $\mathbb{R}$ で $f(x) = 3x + 2$ を実行し、$y \in \mathbb{R}$ を実行します。 $x$と$3x + 2 = y$が欲しいです。解くと$x = \tfrac{y - 2}{3}$が得られます。これは実数で、$f(\tfrac{y - 2}{3}) = (y - 2) + 2 = y$ です。したがって、$f$ は全射的です。
:::

::: example ex:fun-integers-maps (整数の 2 つのマップ)
1. $2n = 2n'$ は $n = n'$ を与えるため、$d \colon \mathbb{Z} \to \mathbb{Z}$、$d(n) = 2n$ は単射法です。その範囲は偶数の整数のセットであり、$1$ を欠いているため、これは全射的ではありません。
2. $q \colon \mathbb{Z} \to \mathbb{Z}$、$q(n) = \lfloor n / 2 \rfloor$。ここで、$\lfloor x \rfloor$ は最大 $x$ までの最大の整数です。各 $m \in \mathbb{Z}$ の $q(2m) = m$ なので、これは全射的です。 $q(0) = q(1) = 0$ 以来、これは単射的ではありません。
:::

## 全単射関数

::: definition def:bijective (全単射関数)
関数が単射と全単射の両方である場合、その関数は **全単射的**です。全単射関数は、全単射、または 1 対 1 対応とも呼ばれます。
:::

全単射 $f \colon A \to B$ は、$A$ の要素と $B$ の要素を組み合わせます。$B$ の各要素は、正確に 1 つの矢印を受け取ります。 $\mathbb{R}$ 上の関数 $f(x) = 3x + 2$ は、@ex:fun-injective-linear と @ex:fun-surjective-linear による全単射です。 @fig:injective-surjective は、発生する可能性のある 4 つのケースを示しています。

::: figure fig:injective-surjective {fig=f1-injective-surjective width=1.0}
4つの機能。 (a) 単射: 右側の要素は 2 つの矢印を受け取りませんが、$b$ は 1 つも受け取りません。 (b) 全射: 右側の各要素には矢印が 1 つずつ表示され、$b$ には 2 つの矢印が表示されます。 (c) 全単射: 右側の各要素には、矢印が 1 つだけ表示されます。 (d) 単射語でも全射語でもない。
:::

::: pitfall pit:fun-domain-codomain-matter
「$x \mapsto x^2$は単射ですか?」という質問ドメインとコドメインを修正するまで答えはありません。 $\mathbb{R}$ から $\mathbb{R}$ までのルールは単射法でも全射法でもありません。 $[0, \infty)$ から $\mathbb{R}$ までは単射的ですが全射的ではありません。 $\mathbb{R}$ から $[0, \infty)$ までは全射的ですが単射的ではありません。 $[0, \infty)$ から $[0, \infty)$ までは全単射です。
:::

有限集合の場合、2 つのプロパティはサイズについて何かを示します。 $f \colon A \to B$ が単射の場合、$A$ の要素の値はすべて異なるため、$B$ には少なくとも $\lvert A \rvert$ 要素が含まれます。 $f$ が全射の場合、$B$ の各要素は $A$ の一部の要素の値であるため、$A$ には少なくとも $\lvert B \rvert$ 要素があります。したがって、有限集合間の全単射は、それらの要素の数が同じ場合にのみ存在します。裏を返すと、これは鳩の巣原理です。$\lvert A \rvert > \lvert B \rvert$ の場合、$A$ から $B$ への関数は単射的ではありません。第 10 章では、全単射をツールとして使用して、サイズの比較を無限集合まで拡張します。

## 組成は特性を維持します

::: proposition prop:comp-injective (注射の複合体は注射です)
$f \colon A \to B$ と $g \colon B \to C$ が単射である場合、$g \circ f$ は単射です。
:::

::: proof
$a, a' \in A$ を $(g \circ f)(a) = (g \circ f)(a')$、つまり $g(f(a)) = g(f(a'))$ とします。 $g$は単射なので、$f(a) = f(a')$。 $f$は単射なので、$a = a'$。
:::

::: proposition prop:comp-surjective (全射の合成は全射です)
$f \colon A \to B$ と $g \colon B \to C$ が全射的である場合、$g \circ f$ は全射的です。
:::

::: proof
$c \in C$ にしましょう。 $g$ は全射法なので、$g(b) = c$ を伴う $b \in B$ が存在します。 $f$ は全射法なので、$f(a) = b$ を伴う $a \in A$ が存在します。続いて$(g \circ f)(a) = g(f(a)) = g(b) = c$。
:::

2 つの証明は反対方向に進みます。注入の証明は $C$ から始まり、最初に $g$ を使用して $A$ に戻ります。全射の証明も $C$ から始まり、$B$ の要素を選択し、次に $A$ の要素を選択します。 2 つの命題を組み合わせると、全単射の結果が得られます。

::: corollary cor:fun-comp-bijective (全単射の合成は全単射です)
$f \colon A \to B$ と $g \colon B \to C$ が全単射の場合、$g \circ f$ は全単射です。
:::

::: proof
@prop:comp-injective により合成は単射的となり、@prop:comp-surjective により全射的になります。
:::

::: lean cor:fun-comp-bijective
:::

::: check chk:fun-inj-surj
1. $f \colon \mathbb{R} \to \mathbb{R}$、$f(x) = x^3$が単射かどうか、また全射かどうかを判断します。各実数には実立方根があるという事実を利用します。
2. $g \colon \mathbb{N} \to \mathbb{N}$、$g(n) = n + 1$についても同様に決定します。
3. $\{1, 2, 3\}$から$\{a, b\}$への単射関数はありますか?全射的なものはありますか？
:::
