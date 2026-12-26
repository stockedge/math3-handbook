---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:pnp-time
1. $5 \cdot 6 / 2 + 1 = 16$、$0000$、$0110$、$1001$、$1111$。
2. $x = 2^n - 1$ の長さは $n$ で、ステップ数は $2^n$ であるため、時間は $2^n$ です。
3. $R_1$ は 3 回名前が付けられ、$\ell(12) = 4$ なので $1 + 3 \cdot 4 = 13$ になります。
:::

::: answer chk:pnp-invariance
1. $O(t^2) = O(n^4)$、指数 $4$。
2. $i = j$ または $i = k$ の場合、$R_i$ を書き込むと、まだ読み取られているオペランドが破壊されます。
3. $256$、単価は $13$。
:::

::: answer chk:pnp-feasible
1. バイナリカウンタは $1$ をカウントします。逆に、長さ $k$ の数値に対して $t \ge 2^{k - 1}$ シンボルを書き込みます。
2. $N$のコード$u$を$p(|u|) < 2^{|u|}$で検索します。
3. $D$ の時間制限を使用しているため、記載どおりではありません。時計が無いと@thm:halt-haltingの証明となります。
:::

::: answer chk:pnp-cook-levin
1. 不変条件により、各行にはちょうど 1 つのヘッドがあるため、そのようなウィンドウは決して発生せず、それらに対して $f$ を定義する必要はありません。
2. $(2 + 1)^2 \cdot 12 = 108$。
3. $x \# y$ を保持するには $T \ge n + p(n)$ が必要で、$T$ ステップ内で停止するということは、$p(n)$ ステップ内で停止することを意味する必要があります。
:::

::: answer chk:pnp-relativize
1. オラクルでは、1 ステップの 1 つのクエリでメンバーが決定されます。それがない場合は、@prop:pnp-bounded-halting-decidable が適用されます。
2. そのため、$i$ 段階で追加された単語は、以前のマシンが見た答えを変更しません。
:::

## 演習

::: solution exr:pnp-successor
@prop:turm-binary-successor では、平均は $t_{\mathrm{Succ}}(n) = 2n + 3$ に対して $2n + 2 + 2^{-n}$ です。
:::

::: solution exr:pnp-polynomial
最初のクレームは $O$ の推移性です。補数の場合は、最後に $0$ と $1$ を入れ替える行を追加します (さらに 2 ステップ)。結合と交差の場合、2 つのテープを備えたマシンが入力の各コピーに対して 1 台のマシンを実行し、答えを結合します。 @thm:pnp-multitape はテープを 1 つ提供します。
:::

::: solution exr:pnp-bh
Pal は回文 $0110$ で $16$ ステップを実行するため、最初の単語は $\mathrm{BH}$ に含まれず、2 番目の単語は含まれます。
:::

::: solution exr:pnp-pal-two-tapes
行 $p, (a, b) \mapsto (a', b'), D_1 D_2, p'$ は両方のテープに作用します。 $\mathit{copy}$ には、$(x, \sqcup) \mapsto (x, x)$、RR、$(\sqcup, \sqcup)$、LL、から $\mathit{rewind}$: $n + 1$ のステップがあります。 $\mathit{rewind}$ は入力上で LS を移動し、次に RS を $\mathit{cmp}$ に移動します: $n + 1$ ステップ。 $\mathit{cmp}$、$(x, x) \mapsto (\sqcup, x)$、RL、および $(x, y) \mapsto (\sqcup, y)$、RS、$x \ne y$ の場合は $\mathit{rej}$。 $\mathit{rej}$は残りをRSで消します。それは$n$ステップです。 $(\sqcup, y)$ では、$\mathit{cmp}$ は $1$ を書き込み、$\mathit{rej}$ は $0$ を書き込み、L を $\mathit{fin}$ に移動し、$\mathit{fin}$ は R を移動して停止します: $2$ ステップ。各単語の合計は $3n + 4$ です。
:::

::: solution exr:pnp-simulation
$197 \cdot (128 + 392 + 4 + 5) + 131 = 104\,344$、$26\,467$の約4倍。境界により、マーカーはラウンドごとに外へ移動できますが、そうではありません。
:::

::: solution exr:pnp-np-sigma
$A \cup B$ の場合、証明書は検証者とその証明書を指定するビットです。 $A \cap B$用、ペア。 $f$ が $r(n)$ の時間内で $A$ を $B$ に短縮する場合、$V_B(f(x), y)$ は、長さ $p(r(|x|))$ の証明書を持つ $A$ の検証者になります。
:::

::: solution exr:pnp-two-step
$9 \cdot 67 + 3 + 2(126 + 270) + 1 = 1399$。パリティは $2$ ステップ後の $1$ で停止するため、式は満たされます。
:::

::: solution exr:pnp-unit-add
$\mathrm{inc}$ と $\mathrm{add}$ は最長レジスターを最大 1 桁長くし、その他のレジスターは最長レジスターを超えることはありません。したがって、すべてのレジスタには最大でも $n + U$ 桁が含まれ、各命令のコストは最大でも $1 + 3(n + U)$ になります。
:::

::: solution exr:pnp-bh-exp
バイナリ カウンタを使用すると、$t < 2^m$ シミュレートされたステップのコストはそれぞれ $O(m)$、3 つのテープでは $O(m 2^m)$、1 つのテープでは $O(m 2^m)$ になります。
:::

::: solution exr:pnp-multitape-general
$n \le t$と$t + 1 \le 2t$、$(t + 1)(4t + 2k + 5) \le 8t^2 + (4k + 10)t \le (4k + 18) t^2$と$2t + 3 \le 5t^2$。 $t < n$ の場合、限界は最大 $(t + 1)(4n + 2k + 5) + 2n + 3 = O(n (t + 1))$ であるため、時間はすべての場合で $O((n + t)^2)$ になります。
:::

::: solution exr:pnp-register-div
教科書除算は、$R_j$、$O(\lambda)$ステップの$b$の各桁ごとに、シフトされた$R_k$を1回比較および減算します。したがって、$\mathrm{mul}$ と同様に $O(\lambda^2)$ がかかり、バインドされた $c(n + C)^2$ が残ります。
:::

::: solution exr:pnp-two-way-tableau
セル $-T, \dots, T$ を使用し、セル $0$ では特殊なケースを使用せずにローカル ルールを使用します。 @eq:pnp-tableau-count で、(a) の $(T + 1)^2$ セルを $(T + 1)(2T + 1)$ に、(b) の $T + 1$ 節を $2T + 1$ に、(c) の $T - 1$ 内部セルを $2T - 1$ に置き換えます。カウントは依然として $O(T^2)$ です。
:::

::: solution exr:pnp-conp
$A$ を $A \in \mathrm{coNP}$ と NP 完全にする。 $B \in \mathrm{NP}$ の場合、$B \le_p A$ は $\overline{B} \le_p \overline{A} \in \mathrm{NP}$ を与えるため、@exr:pnp-np-sigma と $B \in \mathrm{coNP}$ により $\overline{B} \in \mathrm{NP}$ になります。つまり$\mathrm{NP} \subseteq \mathrm{coNP}$。 $B \in \mathrm{coNP}$なら$\overline{B} \in \mathrm{NP} \subseteq \mathrm{coNP}$、つまり$B \in \mathrm{NP}$。
:::

::: solution exr:pnp-bh-np-complete
証明書は $y$ で、$|y| = t$ は @prop:pnp-bounded-halting-decidable と同様にチェックされます。 $M$ および @prop:pnp-np-sigma-one の $p$ を備えた $A \in \mathrm{NP}$ の場合、$x \mapsto \langle M \rangle \# x \# 1^{p(|x|)}$ は $A$ を $\mathrm{BH}_N$ に削減します。
:::

::: solution exr:pnp-cook1971
代入の改ざんは、式がトートロジーではないことを証明します。 $A \in \mathrm{coNP}$ の場合、$f$ は $\overline{A}$ を CNF-SAT に還元します。次に、$\neg f(x)$ がトートロジーであるとき、まさに $x \in A$ となり、ド モルガンの法則により、線形時間で $\neg f(x)$ が DNF になります。
:::

::: solution exr:pnp-baker1975
オラクル マシン $M_1, M_2, \dots$ をクロック $n^i$ でリストし、各マシンを無限に頻繁に実行します。 $n_0 = 0$ と $B_0 = \emptyset$ にしましょう。 $i$ステージでは、$n_i^i < 2^{n_i}$で$n_i > n_{i - 1}^{i - 1}$を選択します。 $M_i$ は、$1^{n_i}$ に対して最大 $n_i^i$ ワード (すべての長さは最大 $n_i^i < n_{i + 1}$) をクエリします。 $1$ と応答した場合は、$B_i = B_{i - 1}$ にします。それ以外の場合は、クエリしなかった長さ $n_i$ のワードを追加します。 $B = \bigcup B_i$ は、$M_i$ がクエリする単語に関して $B_{i - 1}$ と一致するため、$M_i^B$ は段階 $i$ のように応答しますが、$1^{n_i}$ では間違っています。各マシンの多項式時間は $M_i$ なので、$L_B \notin \mathrm{P}^B$ になります。
:::

::: solution exr:pnp-compute
1. $8$、奇数の $1$ を持つ単語。
2. $8449$、$12\,147$、$16\,519$、$21\,565$、$27\,285$、および $33\,679$ (@eq:pnp-tableau-count の場合)。 $337 (T + 1)^2 - N = 683 T + 268$ 以降、比率は $337 = 67 + 270$、セルの条項 (a) と内部セルの条項 (c) になる傾向があります。
:::

::: solution exr:pnp-lean
```lean
import Mathlib.Computability.TuringMachine.Computable

open Turing Computability

example : Nonempty (TM2ComputableInPolyTime encodeBool encodeBool (id : Bool → Bool)) :=
  ⟨idComputableInPolyTime encodeBool⟩

example : (idComputableInPolyTime encodeBool).time = 1 := rfl
```
:::
