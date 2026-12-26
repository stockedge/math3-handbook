---
title: アクス・グロタンディークの定理の応用
---

このセクションでは、$\mathrm{ACF}_p$ の完全性とコンパクトさを利用して、$\mathbb{C}$ 上の多項式に関する定理を証明します。 *多項式マップ* $f \colon \mathbb{C}^n \to \mathbb{C}^n$ はマップ $f = (f_1, \dots, f_n)$ であり、各 $f_i$ は複素係数を持つ $n$ 変数の多項式です。 $\mathbb{C}$ のマップ $x \mapsto x^2$ はオンであり、単射的ではありません。定理は、他の方向が常に成り立つことを示しています。

::: proposition prop:dfn-ax-grothendieck (アックス・グロタンディーク)
各単射多項式マップ $f \colon \mathbb{C}^n \to \mathbb{C}^n$ は全射です。
:::

::: lean prop:dfn-ax-grothendieck
:::

@fig:dfn-ax-grothendieck が示すように、証明は有限体を通過します。有限集合の場合、その主張は鳩の巣原理です。 $\mathbb{F}_p$ の代数閉包は有限体の和集合であるため、主張はそこで成り立ちます。完成度が$\mathrm{ACF}_p$の全モデルに搭載されており、コンパクトさが大型の$p$から特徴的な$0$まで搭載されています。

::: figure fig:dfn-ax-grothendieck {fig=f2-dfn-ax-grothendieck width=0.95}
@prop:dfn-ax-grothendieckの証明の計画。各矢印は、文 $\sigma_{n,d}$ を 1 つ右に運ぶツールに名前を付けます。
:::

## 文

$f$ の係数は $\mathcal{L}_{\mathrm{ring}}$ のシンボルではないため、それらを数値化します。 $n$ と $d$ を修正します。最大次数 $d$ の変数 $x_1, \dots, x_n$ には、有限個の単項式 $m_1, \dots, m_N$ が存在します。変数 $c_{i,j}$ と $i \leq n$ および $j \leq N$ の場合、$f_i(\bar{x})$ を項 $c_{i,1} m_1 + \dots + c_{i,N} m_N$ とします。 $\sigma_{n,d}$を文とします
$$
\forall \bar{c} \, \Big( \forall \bar{x} \, \forall \bar{y} \, \big( \textstyle\bigwedge_{i} f_i(\bar{x}) = f_i(\bar{y}) \to \bigwedge_{i} x_i = y_i \big) \to \forall \bar{z} \, \exists \bar{x} \, \textstyle\bigwedge_{i} f_i(\bar{x}) = z_i \Big) 、
$$
ここで、$\bar{c}$ はすべての $c_{i,j}$ をリストし、各結合は $i = 1, \dots, n$ 上で実行されます。体 $K$ は、最大次数 $d$ の各単射多項式マップ $K^n \to K^n$ が全射である場合に、正確に $\sigma_{n,d}$ を満たします。したがって、@prop:dfn-ax-grothendieck は、すべての $n$ および $d$ に対して $\mathbb{C} \models \sigma_{n,d}$ となります。

## 有限体とその結合

::: lemma lem:dfn-ax-finite
$L$ を有限体とします。各単射多項式マップ $L^n \to L^n$ は全射です。したがって、すべての $n$ および $d$ は $L \models \sigma_{n,d}$ になります。
:::

::: proof
集合 $L^n$ は有限であり、有限集合からそれ自体への単射写像は全射です。
:::

$p$ を素数とし、$K_p$ を $\mathbb{F}_p$ の代数閉包とします。代数から 1 つの事実を取り出します。$K_p$ の各有限部分集合は、$K_p$ の有限部分体に存在します。 $K_p$ の各要素は、$\mathbb{F}_p$ の係数を持つ多項式の根であり、有限個のそのような根は、有限体である $\mathbb{F}_p$ にわたる有限次元の体を生成します。

::: lemma lem:dfn-ax-closure
すべての $n$ および $d$ の各素数 $p$、$K_p \models \sigma_{n,d}$。ということで$\mathrm{ACF}_p \models \sigma_{n,d}$。
:::

::: proof
$f \colon K_p^n \to K_p^n$ を単射多項式マップとし、$\bar{b} \in K_p^n$ とします。 $L$ を、$f$ の係数と $\bar{b}$ の座標を含む $K_p$ の有限サブフィールドとします。 $L$ の要素の和と積は $L$ にあるため、$f$ は $L^n$ を $L^n$ にマップし、制限は単射的です。 @lem:dfn-ax-finiteというのは全射法なので、$\bar{a} \in L^n$の場合は$\bar{b} = f(\bar{a})$になります。これにより、$K_p \models \sigma_{n,d}$ が証明されます。

フィールド $K_p$ は $\mathrm{ACF}_p$ のモデルであり、$\mathrm{ACF}_p$ は @prop:dfn-acf-complete によって完成されます。したがって、$\neg \sigma_{n,d} \notin \mathrm{ACF}_p$、したがって $\sigma_{n,d} \in \mathrm{ACF}_p$ になります。
:::

## 特性 p から特性 0 まで

::: lemma lem:dfn-lefschetz (レフシェッツの原理)
$\sigma$ または $\mathcal{L}_{\mathrm{ring}}$ の各文について、これらのステートメントは同等です。

1. $\mathbb{C} \models \sigma$。
2. $\mathrm{ACF}_0 \models \sigma$。
3. 各素数 $p > N$ に対して $\mathrm{ACF}_p \models \sigma$ のような数値 $N$ があります。
4. 無限に多くの素数の場合は $\mathrm{ACF}_p \models \sigma$ $p$。
:::

::: proof
$\mathrm{ACF}_0$ は完全であり、$\mathbb{C}$ はそのモデルであるため、(1) と (2) は @prop:dfn-complete-iff-equivalent によって等価です。

(2)から(3)まで。セット $F \cup \{\alpha_n : n \geq 1\} \cup \{\neg \chi_n : n \geq 1\}$ の結果は $\sigma$ になります。 @cor:lsk-compactness-consequence によって、有限のサブセットもそれを持ち、そのサブセットは一部の $N$ の $F \cup \{\alpha_n : n \geq 1\} \cup \{\neg \chi_n : n \leq N\}$ にあります。 $p > N$ を備えた $\mathrm{ACF}_p$ のモデルはこれらの文を満たすため、$\sigma$ も満たします。これが@prop:lsk-char-pの主張です。

(3) から (4) までは証明できるものは何もありません。

(4)から(2)へ。 $\mathrm{ACF}_0 \not\models \sigma$ の場合は、完全に $\mathrm{ACF}_0 \models \neg \sigma$ になります。 $\neg \sigma$の(2)から(3)の手順により、$p > N$の$\mathrm{ACF}_p \models \neg \sigma$を備えた$N$が存在します。 $\mathrm{ACF}_p$にはそれぞれモデルがあるので、$p > N$の場合は$\mathrm{ACF}_p \not\models \sigma$となります。これは(4)と矛盾します。
:::

::: lean lem:dfn-lefschetz
:::

::: proof (@prop:dfn-ax-grothendieck の証明)
$f$ を最大 $d$ の程度の単射とする。各素数 $p$ の @lem:dfn-ax-closure、$\mathrm{ACF}_p \models \sigma_{n,d}$ によって。 @lem:dfn-lefschetz、$\mathbb{C} \models \sigma_{n,d}$ による。変数 $\bar{c}$ に $f$ の係数を与えます。含意の仮説が成り立つため、$f$ は全射的です。
:::

この証明では、各点に事前イメージがあることが示されていますが、事前イメージを見つける方法は示されていません。 $\mathbb{C}$ を $\mathrm{ACF}_0$ の任意のモデルに置き換えても @lem:dfn-lefschetz が成り立つため、この定理は同じ証明によって標数 $0$ の各代数的閉体で成り立ちます。代数的に閉じていないフィールド (@chk:dfn-ax-grothendieck) では失敗します。

::: check chk:dfn-ax-grothendieck
1. $x \mapsto x^3$ が $\mathbb{Q}$ から $\mathbb{Q}$ への全射ではない単射写像であることを示します。 $\mathbb{Q}$ の証明のどのステップが失敗しますか?
2. $\sigma_{1,2}$ と書き込みます。
3. コンパクト性は証明のどの段階で使用されますか?
:::
