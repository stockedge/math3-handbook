---
title: 多項式の不変性
---

多項式時間は複数のテープとレジスタ プログラムで同じですが、乗算に 1 ステップかかる場合は異なります。

::: definition def:pnp-time-class (時間クラス)
チューリング機械は、すべての単語 $w$ で停止するかどうかを $A \subseteq \{ 0, 1 \}^*$ と *決定*します。$w \in A$ の場合は $1$、$w \notin A$ の場合は $0$ を頭の下に置きます。 $\mathrm{TIME}(t)$ は $t_M(n) = O(t(n))$ と 1 テープ マシン $M$ によって決定されるセットのクラスであり、
$$ \mathrm{P} = \bigcup_{k \ge 1} \mathrm{TIME}(n^k) . $$
:::

::: lean def:pnp-time-class
:::

## テープ数本

::: theorem thm:pnp-multitape (Several tapes cost a square) {lean="none: the proof builds a simulation of several tapes on one and counts its steps, and it is long"}
$M$ に $k$ テープを持たせて、$A$、$t = t_M(n) \ge n \ge 1$ を決定します。次に、1 テープ マシンは、一定の $c$ に対して、長さ $n$ のワードに対して最大 $(t + 1)(4t + 2k + 5) + 2t + 3 + c\,t$ ステップで $A$ を決定します。したがって、マシンに複数のテープがある場合、$A \in \mathrm{TIME}(t^2)$ および P は変わりません。
:::

::: proof
@thm:turm-multitape の $M'$ を取り出し、$n \le t$ を @eq:turm-square-bound に入れます。クLeanアップには最大 $c_0(n + t) \le 2c_0 t$ ステップが必要なため、$c = 2c_0$ が機能します。 $t \ge 1$ なので、境界は最大でも $(4k + 23 + c) t^2$ です。
:::

一般に正方形は削除できません。Pal2 は $3n + 4$ ステップを実行し、@thm:kolm-palindromes までに回文用のすべての 1 テープ マシンにオーダー $n^2$ の時間を必要とします。

## プログラムを登録する

::: theorem thm:pnp-register-cost (Register programs and machines) {lean="none: this library has no cost model for register programs with arithmetic yet"}
入力と出力は 2 進数で、先頭にゼロはなく、空のワードは $0$ で、$n$ は入力の長さです。

1. 算術演算を備えたすべてのレジスタ プログラム $P$ には、複数のテープと定数 $c$ を備えたマシン $M$ があり、$P$ が停止したときに $M$ が停止し、同じ出力が得られます。 $P$ の実行の対数コストが $C$ である場合、$M$ は最大 $c(n + C)^2$ ステップを実行します。
2. すべての 1 テープ マシン $M$ には、$\mathrm{mul}$ のないレジスタ プログラム $P$ と、レジスタにコード化された $M$ のテープを使用して、$M$ が停止するときにちょうど $P$ が停止するような定数 $c$ があります。 $M$ が $t$ ステップを取る場合、$P$ の単位コストは最大 $c(n + t + 1)$、対数コストは最大 $c(n + t + 1)^2$ になります。
:::

::: proof
1. $M$ は、3 つの作業テープで、各レジスタを独自のテープ上にバイナリで最下位の桁から順に保持します。 $\lambda$ にチャージされた命令は、$i = j$ が害を及ぼさないように、最初にそのオペランドを作業テープにコピーします。キャリーまたはボローを伴う 1 回のスイープは、最大 $c_0 \lambda$ ステップで $\mathrm{inc}$、$\mathrm{dec}$、$\mathrm{add}$、$\mathrm{sub}$、または $\mathrm{half}$ を実行します。 $\mathrm{mul}$ は、$R_k$ の各桁に、最大 $\lambda$ スイープで $R_j$ のシフトされたコピーを追加します。入力と出力には $O(n + C + 1)$ ステップ、および $\sum \lambda^2 \le (\sum \lambda)^2 = C^2$ ステップがかかります。
2. @thm:turm-regm-simulates に続いて、ベース $d = 2^b \ge |\Gamma|$ と、テープ番号 $L$ および @eq:turm-move-numbers の $R$ が続きます。 $d$ を掛けると $b$ 命令 $\mathrm{add}(i, i, i)$、$\lfloor R / d \rfloor$ は $b$ 命令 $\mathrm{half}$、$R \bmod d = R \mathbin{\dot -} d \lfloor R / d \rfloor$ になります。 $P$ は、まず、$O(n)$ 命令で、入力の桁を下位から $R$ に、それぞれのインデックス $i$ の $R := d R + i$ だけ移動します。したがって、$M$ の各ステップのコストは最大でも $c$ 命令です。空白ではないセルは最大でも $n + t$ セル内にあるため、各命令には最大で $1 + 3b(n + t + 2)$ が課金されます。
:::

したがって、部分と @thm:pnp-multitape の両方によって、レジスタ プログラムが $n$ の多項式によって制限される対数コストでセットを決定するとき、そのセットは正確に P にあります。

## 単価

単位コストの場合、$\mathrm{mul}$ はこれを破ります。2 乗により 1 ステップで数値の長さが 2 倍になるからです。プログラム「スクエア」は、
$$ \mathrm{inc}(2), \ \mathrm{inc}(2), \ \mathrm{dec}(1, 6), \ \mathrm{mul}(2, 2, 2), \ \mathrm{dec}(3, 3), \ \mathrm{add}(0, 2, 3), \ \mathrm{halt} , $$
ここで、$R_3 = 0$ は、$\mathrm{dec}(3, 3)$ を $3$ 行にジャンプさせます。

::: proposition prop:pnp-unit-cost (Unit cost is not polynomial) {lean="none: this library has no cost model for register programs with arithmetic yet"}
入力 $n$ では、Square の単位コストは $3n + 4$ で、出力は $2^{2^n}$ (2 進数 $2^n + 1$) です。バイナリで $n \mapsto 2^{2^n}$ を計算するすべてのチューリング マシンは、$n$ に対して少なくとも $2^n + 1 - \ell(n)$ ステップを実行します。
:::

::: proof
$r$ が、それぞれ 3 つの命令、$R_1 = n - r$ および $R_2 = 2^{2^r}$ のライン $3$ から $5$ を通過した後。次に、$\mathrm{dec}(1, 6)$ がジャンプし、$\mathrm{add}$ が $R_2$ を $R_0$ にコピーするため、単位コストは $2 + 3n + 2$ になります。出力には空白ではない $2^n + 1$ 個のセルがあり、そのうち最大 $\ell(n)$ 個が入力を保持していました。 1 ステップで 1 つのセルが書き込まれます。
:::

$\ell(n) \le 3n + 4$ 以降、@thm:pnp-register-cost の対数コストとは異なり、単位コストの多項式がチューリング マシンの時間を制限することはありません。

入力 $10$ では、`Run` は Square に単位コスト $34$ と対数コスト $4188$ を与え、出力 (@fig:pnp-unit-cost) の $1025$ 桁を伴います。

::: figure fig:pnp-unit-cost {fig=f5-pnp-unit-cost width=1.0}
入力 $n = 0, \dots, 10$ を対数スケールで二乗します。単位コスト $3n + 4$ はゆっくりと増加しますが、出力の長さ $2^n + 1$ と対数コストは $n$ ごとに 2 倍になります。
:::

**コブハム・エドモンズの論文**では、実際に解決できる問題は P [@cobham1965; @edmonds1965] にある問題であると述べています。チャーチ・チューリングの理論 (@def:murec-church-turing) と同様、証明することはできません。

::: check chk:pnp-invariance
1. 3 本のテープを備えたマシンは、$5n^2 + n$ の時間内で実行されます。 @thm:pnp-multitape は 1 つのテープに対して何の指数になりますか?
2. @thm:pnp-register-cost の証明で最初にオペランドがコピーされるのはなぜですか?
3. Square は入力 $3$ に対して何を出力しますか?またその単位コストは何ですか?
:::
