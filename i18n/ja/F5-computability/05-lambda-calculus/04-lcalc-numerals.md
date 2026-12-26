---
title: 「数字、真理値、ペア」
---

教会は、$n$ という数字を、何かを $n$ 回行う行為としてコード化しています。

::: definition def:lcalc-church-numeral (教会数字)
$n \in \mathbb{N}$ の場合、$n$ の **教会番号**は次のとおりです。
$$ c_n = \lambda f x.\, f^n x, $$ {#eq:lcalc-numeral}
ここで、$f^0 x = x$ と $f^{n + 1} x = f (f^n x)$。つまり、$c_0 = \lambda f x.\, x$、$c_1 = \lambda f x.\, f x$、$c_2 = \lambda f x.\, f (f x)$です。
:::

::: lean def:lcalc-church-numeral
:::

数値は正規形であるため、@thm:lcalc-unique-normal-form によって、2 つの異なる数値は β に等しくなりません。 $c_n F A \twoheadrightarrow_\beta F^n A$ 以降の操作は次のとおりです。
$$ \begin{aligned} \mathsf{succ} &= \lambda n f x.\, f (n f x), & \mathsf{add} &= \lambda m n f x.\, m f (n f x), \\ \mathsf{mult} &= \lambda m n f.\, m (n f), & \mathsf{exp} &= \lambda m n.\, n m. \end{aligned} $$ {#eq:lcalc-arith}

::: proposition prop:lcalc-arithmetic (Arithmetic on numerals) {lean="none: the proof follows the reductions of the terms for every numeral, and it is long"}
すべての $m, n \in \mathbb{N}$: $\mathsf{succ}\, c_n \twoheadrightarrow_\beta c_{n + 1}$、$\mathsf{add}\, c_m c_n \twoheadrightarrow_\beta c_{m + n}$、$\mathsf{mult}\, c_m c_n \twoheadrightarrow_\beta c_{m n}$、および $n \ge 1$ の $\mathsf{exp}\, c_m c_n \twoheadrightarrow_\beta c_{m^n}$。
:::

::: proof
$\mathsf{succ}\, c_n \twoheadrightarrow_\beta \lambda f x.\, f (c_n f x) \twoheadrightarrow_\beta \lambda f x.\, f (f^n x)$、つまり $c_{n + 1}$ です。 $\mathsf{add}\, c_m c_n \twoheadrightarrow_\beta \lambda f x.\, c_m f (c_n f x) \twoheadrightarrow_\beta \lambda f x.\, f^m (f^n x)$、つまり$c_{m + n}$です。 $\mathsf{mult}\, c_m c_n \twoheadrightarrow_\beta \lambda f.\, c_m (c_n f)$、および$c_n f \twoheadrightarrow_\beta \lambda y.\, f^n y$。この $m$ 回を $x$ に適用すると、$f^{m n} x$ となり、$\mathsf{mult}\, c_m c_n \twoheadrightarrow_\beta c_{m n}$ になります。

パワーについては、$\mathsf{exp}\, c_m c_n \twoheadrightarrow_\beta \lambda f.\, c_m (c_m (\cdots (c_m f)))$、$c_m$ の $n$ コピー、および $k \ge 1$ の誘導により、$f$ に適用される $k$ コピーは、$\mathsf{mult}$ と同様に、$\lambda y.\, f^{m^k} y$ に減少します。
:::

$n = 0$ の場合、電力は $c_1$ (@exr:lcalc-exp-zero) ではなく、$\lambda x.\, x$ になります。通常の順序では、$\mathsf{succ}\, c_2$ は $3$ ステップを実行し、$\mathsf{add}\, c_2 c_3$ は $6$ を実行し、$\mathsf{mult}\, c_2 c_3$ は $7$ を実行し、$\mathsf{exp}\, c_2 c_3$ は $16$ を実行します。ここで、適用順序は $10$ を実行します。 @fig:lcalc-numerals は $c_2 c_2$ をトレースします。

::: figure fig:lcalc-numerals {fig=f5-lcalc-numerals width=1.0}
$c_2 c_2$ の正規次数減少、パワー $2^2$ ($6$ ステップ)。各ステップで短縮された redex には下線が付けられています。バインドされた変数は、2 つが同じ名前を持つ場合、プライムを使用して名前が変更されます。
:::

::: algorithm alg:lcalc-church (数字の出入り)
入力: $n \in \mathbb{N}$、または用語 $t$。出力: $c_n$、または $n$ と $t = c_n$、または「数字ではない」。

1. $c_n$ を構築するには、$f$ を $x$ $n$ 回適用し、$\lambda f x$ を前に置きます
2. $t = \lambda f x.\, B$を読み取り、$B$内のアプリケーション$f (\cdot)$を削除してカウントし、$x$が残っていることを確認します
:::

`church.go` の `Numeral` および `Int` がこれを行います。

## 真理値とペア

真理値は、2 つの引数の間の選択肢としてコード化されます。
$$ \mathsf{true} = \lambda x y.\, x, \quad \mathsf{false} = \lambda x y.\, y, \quad \mathsf{if} = \lambda b x y.\, b x y, \quad \mathsf{iszero} = \lambda n.\, n (\lambda z.\, \mathsf{false})\, \mathsf{true}. $$ {#eq:lcalc-bool}
次に$\mathsf{if}\, \mathsf{true}\, M N \twoheadrightarrow_\beta M$と$\mathsf{if}\, \mathsf{false}\, M N \twoheadrightarrow_\beta N$。テスト $\mathsf{iszero}\, c_0$ は $\mathsf{true}$ に、$\mathsf{iszero}\, c_{n + 1}$ は $\mathsf{false}$ に減少します。

ペアはセレクターを待つ用語です。
$$ \mathsf{pair} = \lambda x y p.\, p x y, \quad \mathsf{fst} = \lambda p.\, p\, \mathsf{true}, \quad \mathsf{snd} = \lambda p.\, p\, \mathsf{false}. $$ {#eq:lcalc-pair}
つまり、$\mathsf{fst}\, (\mathsf{pair}\, a b) \twoheadrightarrow_\beta a$と$\mathsf{snd}\, (\mathsf{pair}\, a b) \twoheadrightarrow_\beta b$です。

## 先代

数字に 1 を加えるのは簡単ですが、$f$ を 1 つ減らすことはできません。クLeanは 1932 年に、ペアを反復処理して前の値を保持する方法を発見しました。しましょう
$$ \mathsf{next} = \lambda p.\, \mathsf{pair}\, (\mathsf{snd}\, p)\, (\mathsf{succ}\, (\mathsf{snd}\, p)), \qquad \mathsf{pred} = \lambda n.\, \mathsf{fst}\, (n\, \mathsf{next}\, (\mathsf{pair}\, c_0 c_0)). $$ {#eq:lcalc-pred}

::: proposition prop:lcalc-predecessor (Predecessor) {lean="none: the proof follows the reductions of the terms for every numeral, and it is long"}
$\mathsf{pred}\, c_0 \twoheadrightarrow_\beta c_0$、および $n$ ごとに $\mathsf{pred}\, c_{n + 1} \twoheadrightarrow_\beta c_n$。
:::

::: proof
$P_0 = \mathsf{pair}\, c_0 c_0$ にしましょう。 $\mathsf{next}\, (\mathsf{pair}\, a\, c_k) =_\beta \mathsf{pair}\, c_k c_{k + 1}$以降、$k \ge 1$、$\mathsf{next}^k P_0 =_\beta \mathsf{pair}\, c_{k - 1} c_k$の帰納法により。 $c_{n + 1}\, \mathsf{next}\, P_0 \twoheadrightarrow_\beta \mathsf{next}^{n + 1} P_0$ なので、$\mathsf{pred}\, c_{n + 1} =_\beta \mathsf{fst}\, (\mathsf{pair}\, c_n c_{n + 1}) =_\beta c_n$、$\mathsf{pred}\, c_0 =_\beta \mathsf{fst}\, P_0 =_\beta c_0$ となります。数字は通常の形式であるため、@thm:lcalc-unique-normal-form のパート 3 は各 $=_\beta$ を $\twoheadrightarrow_\beta$ に変換します。
:::

$\mathsf{pred}\, c_3$ は、通常の順序で $36$ ステップを実行し、適用順序で $43$ ステップを実行します。これにより、ペア内の未使用の値が減ります。

::: check chk:lcalc-numerals
1. $\mathsf{succ}\, c_1$ を通常の形式に変換し、各ステップを記述します。
2. $\mathsf{if}\, (\mathsf{iszero}\, c_2)\, M N \twoheadrightarrow_\beta N$ を表示します。
:::
