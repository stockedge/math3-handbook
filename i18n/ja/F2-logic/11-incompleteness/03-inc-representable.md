---
title: 表現可能な関数
---

@sec:inc-beta は、再帰によって定義された関数には、$\mathfrak{N}$ で式が定義したグラフがあることを示しました。不完全性定理についてはさらに必要があります。構造 $\mathfrak{N}$ だけでなく、理論の公理も関数の値を証明する必要があります。弱い理論 $\mathsf{Q}$ を使用し、それを含む各理論に結果が適用されるようにします。

::: definition def:inc-representable (表現できる関数と集合)
1. 式 $\varphi(x_1, \dots, x_k, y)$ は、すべての $n_1, \dots, n_k \in \mathbb{N}$ に対して、$\mathsf{Q}$ の関数 $f : \mathbb{N}^k \to \mathbb{N}$ を **表します**
$$ \mathsf{Q} \vdash \forall y \, \bigl( \varphi(\bar{n}_1, \dots, \bar{n}_k, y) \leftrightarrow y = \overline{f(n_1, \dots, n_k)} \bigr) . $$
**表現可能な関数** は、$\mathsf{Q}$ で何らかの式が表現される関数です。
2. 式 $\varphi(x_1, \dots, x_k)$ は、すべての $n_1, \dots, n_k$ について、$(n_1, \dots, n_k) \in R$ の場合は $\mathsf{Q} \vdash \varphi(\bar{n}_1, \dots, \bar{n}_k)$、それ以外の場合は $\mathsf{Q} \vdash \neg \varphi(\bar{n}_1, \dots, \bar{n}_k)$ の場合、$\mathsf{Q}$ 内の集合 $R \subseteq \mathbb{N}^k$ を表します。
:::

$f$ を表す式は、$\mathfrak{N} \models \mathsf{Q}$ であるため、$\mathfrak{N}$ の $f$ のグラフも定義します。逆は一般に失敗します。数式は $\mathfrak{N}$ のグラフを定義できますが、$\mathsf{Q}$ はそれについて何も証明しません。表現では、入力ごとに 1 つずつ証明が必要です。

::: example ex:inc-representable (表現可能な関数と集合)
1. 式 $x_1 + x_2 = y$ は加算を表します。 @prop:pa-numerals、$\mathsf{Q} \vdash \bar{n} + \bar{m} = \overline{n + m}$ のパート 1 により、平等のルールにより $\mathsf{Q} \vdash \forall y \, (\bar{n} + \bar{m} = y \leftrightarrow y = \overline{n + m})$ が得られます。乗算も同様に表現されます。
2. 有界式が $\mathfrak{N}$ で定義する各セットは、その式 (@prop:pa-delta-zero-absolute) によって表されます。したがって、$\beta$ の偶数、素数、およびグラフは表現可能なセットです。
3. 式 $y = x_1$ は恒等関数を表し、$y = \bar{7}$ は値 $7$ の定数関数を表します。
:::

2 番目の例では、式が制限されているため、有限探索によって各インスタンスが決定され、$\mathsf{Q}$ の証明がこの探索に従います。関数を計算するプログラムも検索を実行しますが、そのループの範囲が事前にわかっている必要はありません。それでも、与えられた入力に対する計算は有限オブジェクト、つまり一連のステップです。 $\beta$ 関数はこのシーケンスをコード化し、その存在は真の $\Sigma_1$ 文であり、$\mathsf{Q}$ が証明します。これが次の定理の考え方です。その証明にはプログラムの正確な定義が必要ですが、F5 Computability は両方を提供します。

::: proposition prop:inc-representability (表現可能性定理、述べられています)
1. プログラムが計算する各関数 $f : \mathbb{N}^k \to \mathbb{N}$ は、$\mathsf{Q}$ で表現できます。
2. プログラムが $R$ のメンバーシップを決定するように各セット $R \subseteq \mathbb{N}^k$ が $\mathsf{Q}$ で表現可能です。
:::

ここで、「プログラムが $f$ を計算する」とは、プログラムが出力 $f(n_1, \dots, n_k)$ を持つ各入力 $(n_1, \dots, n_k)$ で停止することを意味します。 Go など、任意のサイズの数値を使用できるプログラミング言語を使用できます。 F5 は、通常の正確な定義が同じクラスの関数、つまり *計算可能な関数* を与えることを示します。プログラムがそのセットのメンバーシップを決定するとき、セットは *決定可能* であり、プログラムがその要素を正確に出力するときは *リスト可能* です。

## コーディングの関数は計算可能です

以下の @sec:inc-numbering の 2 つの関数が必要です。これらは計算可能であるため、@prop:inc-representability が適用されます。

1. *数値関数* $\mathrm{num}(n) = \ulcorner \bar{n} \urcorner$。数字 $\bar{n}$ は、$S$ のコピー $n$ を含む正式な文字列 $S S \cdots S \, 0$、つまり $\mathrm{num}(n) = \langle 13, \dots, 13, 12 \rangle$、$n$ エントリ $13$ です。
2. *対角関数* $\mathrm{diag}$。式 $\chi(x)$ のゲーデル数 $m$ について、$x = v_0$ を使用して、自由に出現する $x$ の代わりに $m$ の数値を入れたときに得られる式の数を $\mathrm{diag}(m) = \ulcorner \chi(\bar{m}) \urcorner$ とします。その他の $m$ の場合は、$\mathrm{diag}(m) = 0$ とします。

プログラムは $\mathrm{diag}$ を計算します。$m$ を @alg:inc-decode でデコードし、自由に出現する $v_0$ を数値 $\bar{m}$ に置き換え、結果を @alg:inc-encode でエンコードします。 $\bar{m}$ が閉じているため、$\bar{m}$ の変数はキャプチャできません。 @prop:inc-representabilityのパート1により、$\mathrm{Diag}(x, y)$という式は、$\mathsf{Q}$における$\mathrm{diag}$を表します。

公理セットが決定可能な理論 $T$ ごとに、@prop:inc-derivation-check の関係も決定可能です。 @prop:inc-representability のパート 2 で、式がそれを表します。 @sec:inc-statements はこの式を使用します。

::: check chk:inc-representable
1. 式 $x_1 \cdot x_1 = y$ が $\mathsf{Q}$ の関数 $n \mapsto n^2$ を表すことを示します。
2. $\mathrm{num}(2)$ と式 $\neg (x = 0)$ のゲーデル数を計算します。 $\mathrm{diag}(\ulcorner \neg (x = 0) \urcorner)$という番号を持つ式はどれですか?
3. 式 $\varphi(x)$ は、$\mathfrak{N}$ 内のセット $R$ と、各 $n \in R$ の $\mathsf{Q} \vdash \varphi(\bar{n})$ を定義します。 $\varphi$ は $\mathsf{Q}$ の $R$ を表しますか?
:::
