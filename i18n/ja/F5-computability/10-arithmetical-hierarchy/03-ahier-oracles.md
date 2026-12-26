---
title: オラクルマシン
---

多対 1 還元では、1 つの質問をし、その答えを返します。チューリングは機械に多くの質問 [@turing1939] をさせます。

::: definition def:ahier-oracle (オラクルマシン)
**オラクル マシン** は、@def:rgm-program ともう 1 つの $\mathrm{ask}(r, k)$ の命令を備えたレジスタ マシンです。そのプログラムは Oracle プログラムです。実行にはオラクル、セット $A \subseteq \mathbb{N}$ があります。$R_r \in A$ の場合、$\mathrm{ask}(r, k)$ は次の命令に進み、$R_r \notin A$ の場合、命令 $k$ にジャンプします。
:::

::: lean def:ahier-oracle
:::

Oracle プログラムには @prop:rgm-numbering の形式で番号が付けられ、停止の場合は $0$、$\mathrm{inc}(r)$ の場合は $3r + 1$、$\mathrm{dec}(r, k)$ の場合は $3 \pi(r, k) + 2$、$\mathrm{ask}(r, k)$ の場合は $3 \pi(r, k) + 3$ という新しい命令番号が付けられます。オラクル $A$ を使用した Oracle プログラム $e$ は、ドメイン $W^A_e$ を使用して部分関数 $\varphi^A_e$ を計算します。セットは、そのインジケーター関数が何らかの $\varphi^A_e$ である場合、$A$ で計算可能です。 $W^A_e$の場合は$A$で。

::: definition def:ahier-turing-reducible (チューリング還元性)
$B$ が $A$ で計算可能な場合、集合 $B$ は $A$ に **チューリング還元可能** であり、$B \le_T A$ と書かれます。オラクル $A$ を使用して $\chi_B$ を計算するオラクル プログラムは **チューリング リダクション**です。 $A \le_T B$ および $B \le_T A$ の場合は $A \equiv_T B$ と書き、$B \le_T A$ ではなく $A \le_T B$ の場合は $A <_T B$ と書きます。
:::

::: lean def:ahier-turing-reducible
:::

プログラム `NextIn` は $\mathrm{ask}(1, 5), \mathrm{dec}(1, 7), \mathrm{inc}(0), \mathrm{dec}(2, 2), \mathrm{inc}(1), \mathrm{dec}(2, 1)$ です。レジスタ $2$ は $0$ のままであるため、$\mathrm{dec}(2, k)$ は $k$ へのジャンプです。命令 $1$、$5$、および $6$ は、オラクルが「はい」と言うまで $x$ をステップアップし、命令 $2$ から $4$ は、$R_1$ を $R_0$ に移動します。したがって、`NextIn` は、オラクル セット (@fig:ahier-oracle) 内の最小の $y \ge x$ を出力します。

::: figure fig:ahier-oracle {fig=f5-ahier-oracle width=1.0}
入力 $8$ に対するプログラム `NextIn`。素数は oracle です。影付きのセルは、$16$ の下の素数です。 $8$、$9$、$10$ で「no」となり、$11$ で「yes」となり、$44$ ステップ後に出力 $11$ で停止します。
:::

::: algorithm alg:ahier-oracle (オラクルを使って実行する)
入力: オラクル プログラム $P$、「$x \in A$?」のプロシージャ、入力およびステップ制限。

1. 第 1 章と同様に $P$ を実行します。
2. $\mathrm{ask}(r, k)$ で、$x = R_r$ が $A$ にあるかどうかを尋ね、$x$ とその答えを記録します。はいの場合は続行し、いいえの場合は $k$ に進みます。
:::

```go file=examples/F5/hier/oracle.go region=ask
if ins := p[c.L-1]; ins.Op == Ask {
    x := c.Reg(ins.R)
    ans := in(x)
    qs = append(qs, Query{Step: t, X: x, In: ans})
    if ans {
        c.L++
    } else {
        c.L = ins.K
    }
    continue
}
p.Step(&c) // inc, dec and halt as in regm
```

実行を停止すると、有限の数の質問が行われ、同じ答えを持つオラクルは同じ実行を返します。これが**使用原則**です。 $0$ と $1$ の有限文字列 $\sigma = \sigma(0) \cdots \sigma(m - 1)$ は、すべての $i < m$ が $\sigma(i) = 1 \iff i \in A$ の場合、$A$ の一部であり、$\sigma \subseteq A$ と書かれます。

::: proposition prop:ahier-use (Use principle) {lean="none: this library has oracle machines, but not the link between their runs and Mathlib's RecursiveIn"}
$\varphi^A_e(x) = y$ の場合、一部の $\sigma \subseteq A$ には、$\sigma \subseteq B$ を持つすべての $B$ に対して $\varphi^B_e(x) = y$ が含まれます。さらに、「$x$ 上の $e$ の実行は、$y$ を出力して $t$ ステップ以内に停止し、$\sigma$ の長さ以下の数値についてのみ質問し、$\sigma$ が回答する」は、$e, x, y, t, \sigma$ で決定可能です。
:::

::: proof
$\sigma$ は、実行中に求められるすべての数値よりも長くかかります。 2 番目の部分では、$t$ ステップを実行し、$\sigma$ からの回答を読み取ります。
:::

::: proposition prop:ahier-preorder (チューリング還元性は予約注文です)
1. $A \le_T A$、$A \le_T B$、$B \le_T C$ は $A \le_T C$ を意味します。
2. $A \le_m B$ は $A \le_T B$ を意味します。決定可能なセットはすべて $\le_T$、および $A \equiv_T \overline{A}$ です。
3. $A$ が c.e の場合$B$ と $B \le_T C$ の場合、$A$ は c.e. $C$で。
:::

::: proof
1. プログラム $\mathrm{ask}(1, 3)$、$\mathrm{inc}(0)$ は、オラクル $A$ を使用して $\chi_A$ を計算します。推移性については、$P$ がオラクル $B$ を使用して $\chi_A$ を計算し、$Q$ がオラクル $C$ を使用して $\chi_B$ を計算します。 $P$ では、各 $\mathrm{ask}(r, k)$ を $R_r$ での $Q$ の呼び出しで置き換えます。出力では $1$ が継続し、$0$ では $k$ にジャンプします。マクロ (@prop:rgm-macro) は以前と同様に展開されます。
2. $f(x)$ を計算し、それについて尋ねます。決定可能なセットには質問の必要はありません。 $\overline{A}$ の場合は、答えを交換してください。
3. パート 1 と同様に、$P$ は $A$ で正確に停止します。
:::

::: lean prop:ahier-preorder
:::

## 相対化

第 6 章から第 8 章の証明は、プログラムの実行と変換のみを行うため、すべてのプログラムが固定オラクル $A$ について質問する可能性がある場合にも実行されます。これが相対化です。特に:

- ユニバーサルオラクルプログラム（@alg:halt-universal）があります。
- s-m-n 定理 (@thm:halt-smn) とパディング補題 (@prop:halt-padding) は Oracle プログラムに当てはまります。
- $B$ は、$B$ と $\overline{B}$ が c.e. である場合に限り、$A$ で計算可能です。 $A$ (@thm:cenum-complement) で。

::: check chk:ahier-oracles
1. `NextIn` は、素数をオラクルとして入力 $14$ に対して何を出力しますか?また、質問の数は何ですか?
2. オラクルプログラムは、オラクルが $\emptyset$ のときに、$\varphi_e(e)$ が停止するかどうかを尋ねることができないのはなぜですか?
3. すべてのセット $\le_T$ はその補数ですか?その補数は$\le_m$でしょうか？
:::
