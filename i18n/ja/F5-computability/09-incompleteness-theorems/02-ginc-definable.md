---
title: 計算可能に数えられる意味 sigma-one
---

$\Sigma_1$ 式 $\exists y \, \varphi(x, y)$ は検索です。$y = 0, 1, 2, \dots$ を試して、毎回 $\varphi$ を決定します。したがって、すべての $\Sigma_1$ セットは c.e. です。このセクションではその逆を証明します。登録プログラムの実行を $\Sigma_1$ 式として書き込み、ゲーデルの $\beta$ 関数を使用して実行全体を定量化します。

## プログラムのグラフ

$\beta(c, d, i)$、$c$ を $1 + (i + 1) d$ で割った余り (@def:inc-beta) を思い出してください。 @thm:inc-beta により、一部の $c$ および $d$ では、すべての有限シーケンスは $\beta(c, d, 0), \beta(c, d, 1), \dots$ になります。 F2 は、$w = \beta(c, d, i)$ (@sec:inc-beta) という有界式 $B(c, d, i, w)$ を作成しました。 $\beta(c, d, i) \leq c$ 以降、エントリ上の量化子 $\exists u$ は $S(c)$ によって制限されることができます。

$P$ を $n$ 命令とレジスタ $0, \dots, m$ を持つレジスタ プログラムとし、入力 $x_1, \dots, x_k$ と $k \leq m$ で実行します。構成は $m + 2$ 番号、つまり次の命令の番号 $\ell$、次にレジスタです。 $b = m + 2$を入れてください。実行 $c_0, c_1, \dots, c_t$ は長さ $b(t + 1)$ の 1 つのシーケンスで、構成 $c_s$ が $bs, \dots, bs + m + 1$ の場所を埋めます。 @fig:ginc-betaは@prop:rgm-addの追加プログラム用に表示します。

::: figure fig:ginc-beta {fig=f5-ginc-beta width=1.0}
$(2, 1)$ 上の加算プログラムを 1 つのシーケンスとして実行します。各 $12$ 構成 $c_0, \dots, c_{11}$ は、次の命令 $\ell$ およびレジスタ $R_0$ ～ $R_3$ の $5$ エントリを提供します。構成 $c_s$ は $5s$ の場所から始まります。 $60$ エントリは、$d = 59!$ の $\beta(c, d, i)$ と、$4891$ 桁の数値 $c$ です。
:::

::: algorithm alg:ginc-sigma-one (プログラムを $\Sigma_1$ 式に変換する)
入力: レジスタ プログラム $P$ と入力の数 $k$。出力: $\Sigma_1$ 式 $\mathrm{Graph}_P(x_1, \dots, x_k, y)$。 $B(c, d, i, u)$ および $\ell(s)$ の場合は $B(i, u)$、$\bar{b} \cdot s$ および $\bar{b} \cdot s + \overline{r + 1}$ の場合は $R_r(s)$ と書きます。

1. $\mathrm{Init}$ は、$B(\ell(0), \bar{1})$、$1 \leq r \leq k$ の場合は $B(R_r(0), x_r)$、もう一方の $r$ の場合は $B(R_r(0), 0)$ の結合です。
2. 停止していない命令 $j$ の場合、$\mathrm{Step}_j(s)$ は、$B(\ell(s), \bar{j})$、そのレジスタ $r$ および $\ell(S(s))$ に対する $j$ の効果、および各レジスタ $q \neq r$ に対する $\exists u < S(c) \, (B(R_q(s), u) \wedge B(R_q(S(s)), u))$ の結合です。
3. $\mathrm{inc}(r)$ の効果は $B(\ell(S(s)), \overline{j + 1}) \wedge \exists u < S(c) \, (B(R_r(s), u) \wedge B(R_r(S(s)), S(u)))$ です。
4. $\mathrm{dec}(r, k')$ の効果は $\exists u < S(c) \, \bigl(B(R_r(s), u) \wedge (Z \vee D)\bigr)$ で、$Z$ は $u = 0 \wedge B(R_r(S(s)), 0) \wedge B(\ell(S(s)), \bar{k}')$、$D$ は $\exists v < u \, (B(R_r(S(s)), v) \wedge S(v) = u \wedge B(\ell(S(s)), \overline{j + 1}))$ となります。
5. $\mathrm{Fin}$ は、停止数 $h$ に対する $B(\ell(t), \bar{h})$ と $B(R_0(t), y)$ の論理和です。停止番号は、停止、$n + 1$、および命令ではないジャンプ ターゲットです。
6. $\exists c \, \exists d \, \exists t \, \bigl(\mathrm{Init} \wedge \forall s < t \, \bigvee_j \mathrm{Step}_j(s) \wedge \mathrm{Fin}\bigr)$を返します。
:::

`examples/F5/arith` の関数 `Formula` は、F2 の式のツリーに対してアルゴリズムを実行し、`Expand` は各アトム $B$ をその有界定義で置き換えます。加算プログラムの場合、式には $76$ 原子 $B$ が含まれます。 @fig:ginc-formula は、彼らが座っている場所を示しています。

::: figure fig:ginc-formula {fig=f5-ginc-formula width=1.0}
加算プログラムの $\mathrm{Graph}_P$ の部分。それぞれの原子の数は $B$ です。 $\mathrm{Init}$ には $5$ があり、$\mathrm{inc}$ の各ステップには $10$ があり、$\mathrm{dec}$ の各ステップには $12$ があり、$\mathrm{Fin}$ には $3$ があり、合計 $76$ になります。
:::

::: proposition prop:ginc-graph (Graphs are $\Sigma_1$) {lean="none: the proof needs the beta function inside the language of arithmetic, and it is long"}
各レジスタ プログラム $P$ および各 $k$ では、@alg:ginc-sigma-one の式 $\mathrm{Graph}_P$ は $\Sigma_1$ になります。 $P$ が出力 $m$ で $(n_1, \dots, n_k)$ で停止するとき、正確に $n_1, \dots, n_k, m$ で $\mathfrak{N}$ に保持されます。マップ $P \mapsto \mathrm{Graph}_P$ は計算可能です。
:::

::: proof
ステップ 2 ～ 4 の範囲は、範囲変数が発生しない項であるため、$\exists c \, \exists d \, \exists t$ 以降の式は範囲内になります。 $t$ が出力 $m$ でステップした後に、$P$ が停止するとします。 @thm:inc-beta によって、一部の $c$ および $d$ が実行をコーディングします。 Init が成立し、各 $s < t$ が命令 $\ell(s)$ のステップを満たし、Fin が成立します。逆に、$c$、$d$、$t$ が式を満たすとし、$bs, \dots, bs + m + 1$ の場所から読み取られた構成を $c'_s$ とします。 Init は $c'_0$ が開始であると言っています。 $s < t$ の場合、保持する論理和は停止していない命令の名前を指定し、強制法的に $c'_{s+1}$ を次の構成にします。帰納法により、$c'_s$ は、$s$ ステップ後の実行の構成になります。 Fin は、レジスタ $0$ に $m$ があり、実行が $t$ で停止すると言いました。
:::

## 証人

$\mathrm{Graph}_P$ の真のインスタンスには証人がおり、証人を確認できます。

::: algorithm alg:ginc-witness (証人を作成して確認する)
入力: プログラム $P$ と入力 $n_1, \dots, n_k$。出力: $\mathrm{Graph}_P$ を満たす $c$、$d$、$t$、$m$、または $P$ が停止しない場合は何も出力されません。

1. $P$ を実行します。 $t$ ステップ後に出力 $m$ で停止した場合は、実行を長さ $b(t + 1)$ の 1 つのシーケンスとして書き込みます。
2. @alg:inc-beta によるシーケンスの $c$ および $d$ を検索します。
3. 境界部分を確認します。アトム $B(i, u)$ は剰余です。最初の結合が $B(i, u)$ である量化子 $\exists u < S(c)$ には、候補 $u = \beta(c, d, i)$ が 1 つあります。量化子 $\forall s < t$ は、$t$ 値を通して実行されます。
:::

手順 3 が唯一のショートカットです。バインドされた $S(c)$ には数千桁があり、@alg:pa-delta-zero での検索は決して終わりません。 $B(i, u)$ は 1 つの $u$ に対して成り立つので、答えは同じです。この `examples/F5/arith` のリストは、ステップ 3 と 4 の効果を構築します。

```go file=examples/F5/arith/sigma.go region=effect
if in.Op == regm.Inc {
    return fol.Conj(Beta(l, Num(j+1)),
        Ex("u", fol.F("S", fol.V("c")), fol.Conj(Beta(a, u), Beta(b, fol.F("S", u)))))
}
zero := conj([]*fol.Formula{fol.Equals(u, Num(0)), Beta(b, Num(0)), Beta(l, Num(in.K))})
down := Ex("v", u, conj([]*fol.Formula{Beta(b, v), fol.Equals(fol.F("S", v), u), Beta(l, Num(j+1))}))
return Ex("u", fol.F("S", fol.V("c")), fol.Conj(Beta(a, u), fol.Disj(zero, down)))
```

$(2, 1)$ の追加プログラムの場合、実行には $11$ ステップがかかります。証人には $d = 59!$ があり、$c$ には $4891$ の数字があります。テストでは、プログラムの小さな入力に対する加算、乗算、および切り捨てられた減算の証人をチェックし、間違った出力が失敗するかどうかをチェックします。

## シグマワンセット

::: theorem thm:ginc-ce-sigma-one (C.e. sets are $\Sigma_1$) {lean="none: the proof needs that the graphs of partial recursive functions are Sigma one, which this library has not stated yet"}
セット $A \subseteq \mathbb{N}^k$ は c.e.です。まさに$\Sigma_1$のときです。 $A$ とその補数が両方とも $\Sigma_1$ である場合、正確に決定可能です。
:::

::: proof
$\exists y_1 \cdots \exists y_n \, \varphi$ で $A$ を定義します。 @alg:pa-delta-zero により、$\varphi$ は決定可能な関係を定義し、$A$ はその投影です。したがって、$A$はc.eです。 @prop:cenum-projection により、ペアリング機能 (@alg:rgm-pair) を通じて使用されます。逆に、$A$ をプログラム $P$ (@def:cenum-ce) の関数のドメインとする。次に、$A$ は、$\exists y$ をブロックに移動した後の $\Sigma_1$ である $\exists y \, \mathrm{Graph}_P(x_1, \dots, x_k, y)$ によって定義されます。 2 番目の要求には、再びペアリングを通じて @thm:cenum-complement が続きます。
:::

特に停止セット $K$ (@def:halt-halting-set) は $\Sigma_1$ です。 $U$を@alg:halt-universalのユニバーサルプログラムとし、$\kappa(x) = \exists y \, \mathrm{Graph}_U(x, x, y)$を置きます。次に、$\mathfrak{N} \models \kappa(\bar{e})$ のときはちょうど $e \in K$ になります。第 10 章では、量化子をさらに数えます。このセクションのセットは階層の最初のレベルです。

::: check chk:ginc-definable
1. $0$ から $3$ までのレジスタを持つプログラムに対して、$\mathrm{Init}$ にはアトムがいくつありますか?
2. $\mathrm{Graph}_P$ のステップで停止命令を除外する必要があるのはなぜですか?
3. $K$ の補数は $\Sigma_1$ セットですか?
:::
