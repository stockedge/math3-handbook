---
title: 演習
---

::: exercise exr:inc-code {level=1}
1. 式 $\forall x \, (x = x)$、$0 < S(0)$、$(\bot \to \bot)$ の公式文字列とそのゲーデル数を素数べき乗の積として記述します。
2. ゲーデル数 $2^3 \cdot 3^{10} \cdot 5^{13} \cdot 7^{13}$ を持つ式はどれですか?
:::

::: exercise exr:inc-decode {level=1}
それぞれの数値について、それが数列のコードであるか、記号列のゲーデル数であるか、数式のゲーデル数であるかを判断します。式がある場合は名前を付けます。

1. $72$
2. $100$
3. $108$
4. $2 \cdot 3$
5. $2^{10} \cdot 3^{18} \cdot 5^{13}$
:::

::: exercise exr:inc-beta-values {level=1}
1. $i = 0, 1, 2, 3$ の $\beta(1000, 3, i)$ を計算します。
2. $\beta(763\,101, 6, i)$ が $i = 0, \dots, 4$ の $3, 1, 4, 1, 5$ であることを確認します。
3. すべての $c$ および $i$ について $\beta(c, 0, i) = 0$ であることを表示します。
:::

::: exercise exr:inc-injective {level=2}
@def:inc-godel-number を変更し、$a_i + 1$ の代わりに指数 $a_i$ を使用します。

1. シーケンス $(1)$ と $(1, 0)$ が同じコードを持つことを示します。
2. 新しいコードが、すべてのエントリが少なくとも $1$ などのシンボル文字列であるシーケンスに対して依然として単射的であることを示します。
3. 最後のエントリが $0$ ではないシーケンスに対して単射的であることを示します。導出コードは依然として導出を決定しますか?
:::

::: exercise exr:inc-find-beta {level=2}
1. シーケンス $2, 0, 1$ で @alg:inc-beta を手動で実行します。各ステップの後に、$s$、$d$、係数、および $t$、$c$、および $M$ の値を与えます。
2. この$d$の場合、結果は$\beta(c, d, i) = 2, 0, 1$で最小の$c$でしょうか？
:::

::: exercise exr:inc-double {level=2}
1. 式 $y = x + x$ が $\mathsf{Q}$ の関数 $n \mapsto 2n$ を表すことを示します。
2. 式 $x_1 < x_2$ が $\mathsf{Q}$ の集合 $\{ (n, m) : n < m \}$ を表すことを示します。
3. フィボナッチ数は $F_0 = 0$、$F_1 = 1$、$F_{i + 2} = F_i + F_{i + 1}$ です。 $\mathfrak{N}$ のセット $\{ (x, y) : y = F_x \}$ を定義する @sec:inc-beta の形式で式を記述します。
:::

::: exercise exr:inc-formula-codes {level=2}
各セットのメンバーシップを決定するプログラムについて説明し、どこで @prop:inc-coding-injective を使用するかを述べます。

1. 数式のゲーデル数のセット。
2. ゲーデル数の文のセット。
3. $\mathsf{Q}$ の公理のゲーデル数のセット。
:::

::: exercise exr:inc-con-pa {level=2}
$T = \mathsf{PA} \cup \{\neg \mathrm{Con}_{\mathsf{PA}}\}$ にしましょう。

1. $T$ が一貫していることを示します。
2. $T$ が $\omega$ に一貫性がないことを示します。
3. $\mathfrak{N}$ で $T$ は真ですか?これは @thm:inc-first のパート 2 について何を示していますか?
:::

::: exercise exr:inc-compute {level=2 compute=true}
パッケージexamples/F2/godelを使用してください。

1. 公理 Q1 のゲーデル数 $\forall x \, \neg (S(x) = 0)$ を計算します。 10 進数は何桁ありますか?もう一度デコードしてください。
2. $n = 0, \dots, 5$ の $\mathrm{num}(n)$ とそれぞれの桁数を計算します。
3. $3, 1, 4, 1, 5$ で @alg:inc-beta を実行し、その $c$ を @fig:inc-beta の $c = 763\,101$ と比較します。
:::

::: exercise exr:inc-beta-lcm {level=3}
1. @thm:inc-beta の証明が、$s!$ の代わりに $1, 2, \dots, s$ の最小公倍数に等しい $d$ で機能することを示します。
2. $d = s$ が常に機能するとは限らないことを示します。シーケンス $1, 0, 0, 0$ では、$s = 3$ があり、$\beta(c, 3, i) = 1, 0, 0, 0$ を持つ $c$ はありません。
:::

::: exercise exr:inc-diagonal-parameters {level=3}
パラメータを使用して対角補題を証明します。式 $\psi(y, z_1, \dots, z_j)$ ごとに、次の式 $\chi(z_1, \dots, z_j)$ があります。
$$ \mathsf{Q} \vdash \chi \leftrightarrow \psi(\overline{\ulcorner \chi \urcorner}, z_1, \dots, z_j) . $$
自由変数 $x, z_1, \dots, z_j$ を含む数式に対して関数 $\mathrm{diag}$ を定義し、@thm:inc-diagonal の証明に従います。
:::

::: exercise exr:inc-tarski-models {level=3}
1. $\mathfrak{M}$ を $\mathsf{Q}$ のモデルとします。 $\mathfrak{M} \models \sigma$ の場合に限り、各文に対して $\sigma$、$\mathfrak{M} \models \mathrm{True}(\overline{\ulcorner \sigma \urcorner})$ となるような式 $\mathrm{True}(y)$ は存在しないことを示します。
2. 各文 $\sigma$ に対して $\mathsf{Q} \vdash \mathrm{True}(\overline{\ulcorner \sigma \urcorner}) \leftrightarrow \sigma$ を含む式 $\mathrm{True}(y)$ は存在しないと結論付けます。
:::

::: exercise exr:inc-th-not-listable {level=3}
1. $\operatorname{Th}(\mathfrak{N})$ の文をリストするプログラムがないことを示します。理論が完全であることを使用してください、@prop:inc-representability および @thm:inc-tarski。
2. プログラムが $\mathcal{L}_A$ の真の $\Sigma_1$ 文をリストすることを示します。
:::

::: exercise exr:inc-rosser {level=3}
$z \leq x$ は $\exists v \, (v + z = x)$ を表します。

1. $n \in \mathbb{N}$、$\mathsf{Q} \vdash \forall z \, (z \leq \bar{n} \to z = \bar{0} \vee \dots \vee z = \bar{n})$、$\mathsf{Q} \vdash \forall x \, (x = \bar{0} \vee \dots \vee x = \bar{n} \vee \bar{n} \leq x)$のそれぞれについて、$n$で帰納法によって示します。
2. @cor:inc-rosserを証明してください。
:::

::: exercise exr:inc-godel-paper {level=4 source=godel1931}
[@godel1931] のセクション 2 を読んでください。シンボルとシーケンスのコーディングを @def:inc-godel-number と比較し、一連の定義を通じて「$x$ は証明可能な式である」という関係にどのように到達するかを説明します。
:::

::: exercise exr:inc-smith {level=4 source=smith2013}
[@smith2013] の導出可能性条件の扱いを読んでください。 D3 の証明には $\mathsf{PA}$ の帰納公理が必要であるのに、なぜ D1 が $\mathsf{Q}$ に成り立つのかを説明してください。
:::
