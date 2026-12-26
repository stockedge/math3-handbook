---
title: 結果
---

このセクションの各結果は、@thm:halt-halting への還元または対角引数によって、一部の自然オブジェクトを計算できないことを示しています。

## 実行時間の制限なし

$e$ で停止するプログラムは、いくつかのステップを経た後に停止します。その数を事前に制限できれば、ユニバーサル プログラムはその時間だけ待つ必要があります。

::: proposition prop:halt-time-bound (計算可能な時間制限なし)
すべての $e \in K$ について、$e$ 上の $P_e$ の実行が $b(e)$ ステップ内で停止するような合計計算可能な関数 $b$ はありません。
:::

::: proof
$b$ がそのような関数であるとします。 $e \in K$ かどうかを判断するには、$b(e)$ を計算し、$e$ で $b(e)$ ステップの $P_e$ を実行し、それまでに実行が停止していれば $1$ を、停止していなければ $0$ を答えます。 $b(e)$ ステップの実行は計算可能です。$\operatorname{init}_1(e, e)$ から開始して、最大 $b(e)$ 回 $\operatorname{step}$ を適用し、毎回 $\operatorname{Halt}$ をテストします (@thm:murec-step-primitive)。 $e \in K$ の場合、実行は $b(e)$ ステップ内で停止し、答えは $1$ になります。 $e \notin K$ の場合、実行は停止しないため、答えは $0$ になります。したがって、$\chi_K$ は計算可能ですが、これは @thm:halt-halting と矛盾します。
:::

::: lean prop:halt-time-bound
:::

$e$ 上の $P_e$ の実行時間は、ドメイン $K$ を使用して部分的に計算可能です。この命題で除外されるのは、計算可能な範囲の合計です。

## 忙しいビーバー

第 2 章では、Rado の関数 $\Sigma(n)$ を定義しました。これは、$n$ 状態のマシンが停止時にブランク テープに残す $1$ の最大数 (@def:turm-busy-beaver) です。第 2 章の検索では下限のみが得られ、Lin はそれらが $n = 3$ に対して正確であることを証明しました。遅く停止するマシンと決して停止しないマシンを区別できないため、検索ではそれ以上のことはできません。次の定理は、どのメソッドもそれができないことを示しています。

::: theorem thm:halt-busy-beaver (Radó) {lean="none: this library has no busy beaver function yet"}
計算可能な関数の合計 $f \colon \mathbb{N} \to \mathbb{N}$ ごとに、すべての $n \ge n_0$ に対して $\Sigma(n) > f(n)$ を含む $n_0$ が存在します。特に、$\Sigma$ は計算可能ではなく、$S$ も計算可能ではありません。
:::

::: proof
$F(x) = x^2 + \sum_{i \le x} f(i)$ にしましょう。次に、$F$ は合計であり、$i \le x$ のループによって計算可能です。 $F(x) \ge f(x)$ および $F(x) \ge x^2$ を満たしており、$F(x + 1) - F(x) = 2x + 1 + f(x + 1) > 0$ 以降増加しています。

@thm:turm-equivalence と @exr:turm-two-symbols-proof により、テープ アルファベット $\{ \sqcup, 1 \}$ を持つマシン $M_F$ は、@def:turm-computable の意味で $F$ を計算します。 $M_F$ は、行のない状態 $h$ に入ることによってのみ停止すると仮定できます。欠落している各行 $q, a$ を $q, a \mapsto a, \mathrm{R}, h'$ に置き換えます。ここで、$h'$ は、行 $h', b \mapsto b, \mathrm{L}, h$ を持つ新しい状態です。 $h$以外の$M_F$の状態数を$C$とする。

$x \ge 1$ の場合、$\mathrm{Wr}_x$ を、状態 $A_1, \dots, A_x, B$ と、$i < x$、$A_x, \sqcup \mapsto 1, \mathrm{L}, B$、および $B, \sqcup \mapsto \sqcup, \mathrm{R}, h$ の行 $A_i, \sqcup \mapsto 1, \mathrm{L}, A_{i + 1}$ を持つマシンとします。ブランクテープでは、$1^x$ を右から左に書き込み、$x + 1$ ステップの後、最初の $1$ のヘッドで停止します。 $x = 0$ の場合、$\mathrm{Wr}_0$ には $B$ という 1 つの状態があります。 3 台のマシンを 1 台のマシン $M$ に結合します: $\mathrm{Wr}_x$、次に $\mathrm{Wr}_x$ が $h$ に入る場所から始まる $M_F$ のコピー、次に最初のマシンが $h$ に入る場所から始まる $M_F$ の 2 番目のコピー。空のテープでは、$M$ は $1^x$ を書き込み、それを $1^{F(x)}$ に変換し、次に $1^{F(F(x))}$ に変換します。毎回、@def:turm-computable の要求に応じて、1 つおきのセルが空白になります。

@def:turm-busy-beaver の形式では、$M$ の停止状態は $H$ であり、$M$ に欠けている行 (その実行では決して使用されない) はすべて、読み取ったものを書き込み、右に移動して $H$ に進みます。したがって、$M$ には $n = x + 1 + 2C$ 状態があり、
$$ \Sigma(x + 1 + 2C) \ge F(F(x)). $$ {#eq:停止ビーバーバウンド}
ここで、$x$ が $x^2 > x + 1 + 2C$ よりも大きいとします。 $F$は増えており、$F(x) \ge x^2$なので、
$$ F(F(x)) \ge F(x^2) > F(x + 1 + 2C) \ge f(x + 1 + 2C). $$
@eq:halt-beaver-bound を使用すると、$n = x + 1 + 2C$ に対して、そのようなすべての $x$ に対して、したがって、いくつかの $n_0$ 以降のすべての $n$ に対して、$\Sigma(n) > f(n)$ が与えられます。

$\Sigma$ が計算可能であれば、$f = \Sigma$ の定理により $\Sigma(n) > \Sigma(n)$ が得られます。 $S(n) \ge \Sigma(n)$ 以降、関数 $S$ も計算可能な関数の合計を超えてしまい、計算できなくなります。
:::

@fig:halt-busy-beaver は、既知の値を 2 つの高速関数と比較します。 $n = 4$ までは値が小さく、$\Sigma(4) = 13$ は $2^4 = 16$ より小さくなります。 $n = 5$ では、$\Sigma(5) = 4098$ は $34$ の $5! = 120$ 倍を超え、$S(5)$ は約 $393\,000$ 倍になります。

::: figure fig:halt-busy-beaver {fig=f5-halt-busy-beaver width=0.85}
ビジー ビーバー関数は、対数スケールで、$2^n$ および $n!$ に加えて、$n \le 5$ に対する $\Sigma(n)$ および $S(n)$ を関数します。 $\Sigma$、$S$の値は第2章の表の値です。
:::

## 全体拡張のない関数

部分的な計算可能な関数は、本質的な方法で未定義にすることができます。計算可能な合計拡張がまったくない場合もあります。

::: theorem thm:halt-no-extension (計算可能な拡張を持たない関数)
部分関数 $\psi(e) \simeq \varphi_e(e) + 1$ は部分計算可能で、その定義域は $K$ ですが、合計計算可能な関数 $g$ は、すべての $e \in K$ に対して $g(e) = \psi(e)$ を持ちません。
:::

::: proof
$\psi(e) \simeq \Phi(e, e) + 1$ は @thm:halt-universal によって部分的に計算可能であり、$\varphi_e(e) \downarrow$ のときに正確に定義されます。 $g$ を合計計算可能とし、$d$ を $g$ のインデックスとします。次に、$\varphi_d(d) = g(d)$ が定義されているため、$d \in K$ になります。 $g$ が $\psi$ を拡張した場合、$g(d) = \psi(d) = \varphi_d(d) + 1 = g(d) + 1$ になりますが、これは false です。
:::

::: lean thm:halt-no-extension
:::

集合 $\{ e : \varphi_e \text{ total} \}$ も決定可能ではなく (@exr:halt-total-set)、第 8 章では、それがリスト化さえできないことが示されています。

::: check chk:halt-consequences
1. @thm:halt-busy-beaver の証明にマシン $\mathrm{Wr}_2$ の行を書き込み、その実行を空のテープに書き込みます。
2. @thm:halt-no-extension の証明を $\psi$ 自体に適用します。これは部分的に計算可能です。なぜ矛盾がないのでしょうか？
3. @thm:halt-busy-beaver の証明に、なぜ $F$ が必要なのでしょうか? $f(x) = 0$ の $\Sigma(x + 1 + 2C) \ge f(f(x))$ では何が問題になりますか?
:::
