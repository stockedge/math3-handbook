---
title: 演習
---

::: exercise exr:lcalc-free {level=1}
$(\lambda x.\, x y)(\lambda y.\, y z)\, x$ の自由変数と、束縛と自由の両方の変数がない α に相当する項を与えます。
:::

::: exercise exr:lcalc-first {level=1}
$(\lambda x y.\, x) a b$ と $(\lambda x y.\, x)(\lambda z.\, z)\, a b$ を通常の形式に還元し、歩数をカウントします。
:::

::: exercise exr:lcalc-add {level=2}
通常の順序で $\mathsf{add}\, c_2 c_3$ を $c_5$ に削減し、$6$ の各ステップを記述します。
:::

::: exercise exr:lcalc-and {level=2}
$\mathsf{true}$ および $\mathsf{false}$ に $\mathsf{and}$、$\mathsf{or}$、$\mathsf{not}$ という用語を与えて、その表を確認します。
:::

::: exercise exr:lcalc-strategies {level=2}
$D = \lambda x.\, x x x$ にしましょう。 $(\lambda x.\, z)(D D)$ を通常の順序と適用順序で削減します。期間のサイズはどうなりますか?
:::

::: exercise exr:lcalc-exp-zero {level=2}
1. $\mathsf{exp}\, c_m c_0 \twoheadrightarrow_\beta \lambda x.\, x$ であり、これが $c_1$ と β に等しくないことを示します。
2. $\lambda m n.\, n\, (\mathsf{mult}\, m)\, c_1$ がすべての $n$ に対して $m^n$ を計算することを示します。
:::

::: exercise exr:lcalc-ackermann {level=3}
$T = \lambda f n.\, n f (f c_1)$ とすれば、$\mathsf{ack} = \lambda m.\, m T\, \mathsf{succ}$ になります。

1. @def:prec-ackermannの関数$A$に対して$\mathsf{ack}\, c_m c_n =_\beta c_{A(m, n)}$であることを示します。
2. 第 3 章では、$A$ が原始帰納的ではないことを証明します。反復によって構築された $\mathsf{ack}$ がこれと矛盾しないのはなぜですか?
:::

::: exercise exr:lcalc-weak-cr {level=3}
1. $M \to_\beta N_1$ と $M \to_\beta N_2$ の場合、$N_1$ と $N_2$ には共通のリダクションがあることを示します。
2. パーツ 1 のプロパティを使用して、オブジェクト $a, b, c, d$ とそれらの間のステップを検索します。$b$ には 2 つの異なる正規形があります。これが @thm:lcalc-church-rosser と矛盾しないのはなぜですか?
:::

::: exercise exr:lcalc-eater {level=3}
すべての項 $N$ に対して $M N =_\beta M$ を含む項 $M$ を見つけ、$M$ に β 正規形がないことを証明します。
:::

::: exercise exr:lcalc-bracket-beta {level=3}
@eq:lcalc-ski によって λ 項として読み取られる、λ 項 $M$ のコンビネータへの変換が、$M$ と β に等しいことを示します。
:::

::: exercise exr:lcalc-undecidable {level=3}
第 6 章では、レジスタ プログラム $e$ と入力 $x$ に対して、$e$ が $x$ で停止するかどうかを決定するプログラムがないことを証明します。閉じた λ 項が β 正規形を持つかどうかを決定するプログラムは存在しないと結論付けます。
:::

::: exercise exr:lcalc-church1941 {level=4 source=church1941}
1941 年のチャーチの本は λI 計算で機能し、$\lambda x.\, M$ は $x$ が $M$ で空いている場合にのみ用語になります。

1. $M$ が λI 項であり、$M \to_\beta N$ である場合、$N$ は $\operatorname{FV}(N) = \operatorname{FV}(M)$ をもつ λI 項であることを示します。
2. $c_0$、$c_1$、$\mathsf{succ}$、$\mathsf{add}$、$\mathsf{mult}$、$\mathsf{K}$ のどれが λI 項ですか?なぜチャーチは数字を $1$ から始めたのでしょうか?
:::

::: exercise exr:lcalc-schonfinkel1924 {level=4 source=schonfinkel1924}
Schönfinkel の論文には、$\mathsf{S}$ と $\mathsf{K}$ に加えて、$\mathsf{B}$ と $\mathsf{C}$ と $\mathsf{B}\, f g x = f (g x)$ と $\mathsf{C}\, f x y = f y x$ の組み合わせがあります。 $\mathsf{S}$と$\mathsf{K}$で$\mathsf{B}$と$\mathsf{C}$を書いて弱いステップで確認してください。
:::

::: exercise exr:lcalc-compute {level=2 compute=true}
Go パッケージ `examples/F5/lambda` を `examples` の `go test ./F5/lambda` とともに使用するか、独自のプログラムを使用します。

1. $n \le 5$の$\mathsf{fact}\, c_n$を通常の順序で減らして、@fig:lcalc-factorialの手順を確認してください。
2. $m, n \le 3$ に対して $\mathsf{ack}\, c_m c_n$ を減らし、$\mathsf{ack}\, c_3 c_3$ が $3\,795$ ステップで $c_{61}$ に達することを確認します。
3. $c_2$ をコンビネータに変換し、それを $f$ と $x$ に適用し、弱いステップを $f (f x)$ までカウントします。
:::

::: exercise exr:lcalc-lean {level=2 lean=true}
Leanでは、`Church α := (α → α) → α → α`で2つの数値の積を定義し、$2 \cdot 3 = 6$と`rfl`をチェックします。 `ℕ` から `Church α` へのマップ `ofNat` を定義し、`Church.add (ofNat m) (ofNat n) = ofNat (m + n)` であることを証明します。
:::

::: lean exr:lcalc-lean
:::
