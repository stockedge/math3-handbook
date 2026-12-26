---
title: 「不動点と再帰」
---

帰納的定義では、右側で定義する関数に名前が付けられますが、λ 項には名前がありません。解決策は、定義を方程式として読み取ることです。階乗は、$f$ を $\lambda n.\, \text{if } n = 0 \text{ then } 1 \text{ else } n \cdot f(n - 1)$ に送信するマップの固定点です。

::: theorem thm:lcalc-fixed-point (不動点定理)
すべての用語 $F$ に対して、$F X =_\beta X$ を含む用語 $X$ があります。そのような $X$ の 1 つは $\mathsf{Y} F$ です。
$$ \mathsf{Y} = \lambda f.\, (\lambda x.\, f (x x))(\lambda x.\, f (x x)). $$ {#eq:lcalc-y}
:::

::: proof
$W = \lambda x.\, F (x x)$ にしましょう。次に、$\mathsf{Y} F \to_\beta W W \to_\beta F (W W)$、$F (\mathsf{Y} F) \to_\beta F (W W)$。したがって、$\mathsf{Y} F$ と $F (\mathsf{Y} F)$ には共通のリダクト $F (W W)$ と $F (\mathsf{Y} F) =_\beta \mathsf{Y} F$ があります。
:::

::: lean thm:lcalc-fixed-point
:::

すべての $F$ に対する $Z F =_\beta F (Z F)$ を含む閉じた項 $Z$ は、**固定小数点コンビネータ**です。 $\mathsf{Y}$ はカリーのものです。

::: proposition prop:lcalc-y-combinator (2 つの固定小数点コンビネータ)
1. $\mathsf{Y}$ は固定小数点コンビネータですが、変数 $g$ の場合、$\mathsf{Y} g$ は $g (\mathsf{Y} g)$ にはなりません。
2. チューリング用語 $\Theta = A A$ ($A = \lambda x f.\, f (x x f)$) は、$2$ ステップでの $\Theta F \twoheadrightarrow_\beta F (\Theta F)$ との固定小数点コンビネータです。
:::

::: proof
1. $V = \lambda x.\, f (x x)$ とすると、$\mathsf{Y} = \lambda f.\, V V$、そして $W = V[g/f]$ になります。リダクションの長さに関する帰納法により、$\mathsf{Y} g$ のすべてのリダクションは、一部の $k \ge 0$ では $(\lambda f.\, f^k (V V))\, g$ または $g^k (W W)$ になります。これらはどれも $g (\mathsf{Y} g)$ ではありません。
2. $\Theta F = A A F \to_\beta (\lambda f.\, f (A A f)) F \to_\beta F (A A F) = F (\Theta F)$。
:::

::: lean prop:lcalc-y-combinator
:::

@fig:lcalc-y は両方を描きます。

::: figure fig:lcalc-y {fig=f5-lcalc-y width=1.0}
左: $\mathsf{Y} g$ と $g (\mathsf{Y} g)$ は互いに減少しませんが、両方とも $g (W W)$ に達し、$W = \lambda x.\, g (x x)$: $2$ ステップおよび $1$ に達します。右: チューリングの $\Theta g$ は $2$ ステップで $g (\Theta g)$ に達するため、展開は縮小になります。
:::

## 再帰

帰納的定義は固定点になりました。階乗については、
$$ \mathsf{F} = \lambda f n.\, \mathsf{if}\, (\mathsf{iszero}\, n)\, c_1\, (\mathsf{mult}\, n\, (f\, (\mathsf{pred}\, n))), \qquad \mathsf{fact} = \mathsf{Y}\, \mathsf{F}. $$ {#eq:lcalc-fact}
次に、$\mathsf{fact} =_\beta \mathsf{F}\, \mathsf{fact}$、つまり $\mathsf{fact}\, c_0 =_\beta c_1$、そして $n \ge 1$
$$ \mathsf{fact}\, c_n =_\beta \mathsf{if}\, (\mathsf{iszero}\, c_n)\, c_1\, (\mathsf{mult}\, c_n\, (\mathsf{fact}\, (\mathsf{pred}\, c_n))) =_\beta \mathsf{mult}\, c_n\, (\mathsf{fact}\, c_{n - 1}). $$
$n$、$\mathsf{fact}\, c_n =_\beta c_{n!}$ の帰納法、および @thm:lcalc-unique-normal-form、$\mathsf{fact}\, c_n \twoheadrightarrow_\beta c_{n!}$ による。 @fig:lcalc-factorial は歩数をカウントします。

Ackermann-Péter 関数 (@def:prec-ackermann) には、固定小数点コンビネータを使用せずに構築された項もあります。$\mathsf{ack} = \lambda m.\, m\, (\lambda f n.\, n f (f c_1))\, \mathsf{succ}$ は反復を繰り返します (@exr:lcalc-ackermann)。

::: figure fig:lcalc-factorial {fig=f5-lcalc-factorial width=1.0}
正規順序は、対数スケールで $\mathsf{fact}\, c_n$ から $c_{n!}$ まで、$n \le 6$ の場合は $12$ から $666\,652$ までです。破線は $n!$ です。$c_{n!}$ は $f$ の $n!$ アプリケーションを書き出すため、ステップの増加は少し速くなります。
:::

ここでは通常の順序が必要です。適用順序は $\mathsf{Y}$ の $\lambda f$ の下で減少し、その $V V$ を永久に展開します。引数を評価する言語は、最初に再帰呼び出しを $\lambda$ でラップします。

::: check chk:lcalc-fixed-points
1. $\Theta$ を使用して、$X =_\beta X\, a$ で用語 $X$ を検索します。
2. $\mathsf{Y}\, \mathsf{I}$ と $\mathsf{I} = \lambda x.\, x$ が正規形のない項なのはなぜですか?
:::
