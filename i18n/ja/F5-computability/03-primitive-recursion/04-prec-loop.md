---
title: 「LOOPプログラム」
---

@alg:prec-eval のループは、開始前に固定カウントでパスを実行します。このようなループのみを備えたプログラミング言語は、要点を明確にします。そのプログラムは永久に実行することはできず、基本的な再帰関数を正確に計算します。

::: definition def:prec-loop-program (LOOPプログラム)
**LOOP プログラム** は、レジスタ $R_0, R_1, R_2, \dots$ 上の命令の有限リストであり、それぞれ次の 4 種類のいずれかです。

1. $R_i \leftarrow 0$;
2. $R_i \leftarrow R_i + 1$;
3. $R_i \leftarrow R_j$;
4. $\mathrm{LOOP}\ R_i\ \mathrm{DO}\ Q\ \mathrm{END}$、$Q$ は LOOP プログラム、ループの *本体* です。

プログラムは命令を順番に実行します。ループは開始時に $R_i$ 内の数値 $n$ を読み取り、その本体を $n$ 回実行します。本体内部の $R_i$ を変更しても、$n$ は変更されません。プログラムは、$R_1, \dots, R_k$ の $x_1, \dots, x_k$ と他のすべてのレジスタの $0$ で開始され、$x \in \mathbb{N}^k$ ごとに $R_0$ の $f(x)$ で終了するとき、$f \colon \mathbb{N}^k \to \mathbb{N}$ を *計算します。
:::

::: lean def:prec-loop-program
:::

プログラムの *深さ* は、相互にネストされたループの最大数であり、ループのないプログラムの場合は $0$ です。すべての LOOP プログラムはプログラム上の誘導によって停止します。ループのない命令は 1 ステップであり、ループは固定回数停止するプログラムを実行します。したがって、LOOP プログラムは、$k \ge 1$ 個の引数の合計関数を計算します。

::: algorithm alg:prec-loop (LOOPプログラムを実行する)
入力: LOOP プログラム $p$ およびレジスタ $r$。出力: 最後のレジスタと実行された命令の数。

1. $s \leftarrow 0$
2. 各命令 $I$ の $p$ の順序: $s \leftarrow s + 1$、および
- $I$ が $R_i \leftarrow 0$、$R_i \leftarrow R_i + 1$、または $R_i \leftarrow R_j$ の場合は、記載どおりに $r$ を変更します。
- $I$ が $\mathrm{LOOP}\ R_i\ \mathrm{DO}\ Q\ \mathrm{END}$ の場合、$n \leftarrow r_i$ および $n$ 回、このアルゴリズムによって $r$ で $Q$ を実行し、そのカウントを $s$ に加算します。
3. $r$ と $s$ を返します
:::

パッケージの関数 `RunLoop` がこれを実行します。ループは開始時に 1 つの命令としてカウントされます。

```go file=examples/F5/prec/loop.go region=loop
// RunLoop runs a LOOP program on the registers r and returns the number of
// instructions it executes, counting a loop once on entry. The number of
// passes of a loop is read once, when the loop starts, so changes to its
// register inside the body do not change it.
func RunLoop(p []LInstr, r []int) int {
    steps := 0
    for _, in := range p {
        steps++
        switch in.Op {
        case LZero:
            r[in.R] = 0
        case LInc:
            r[in.R]++
        case LCopy:
            r[in.R] = r[in.S]
        case LLoop:
            for n := r[in.R]; n > 0; n-- {
                steps += RunLoop(in.Body, r)
            }
        }
    }
    return steps
}
```

プログラム AddL は $R_0 \leftarrow R_1$ で、その後に $\mathrm{LOOP}\ R_2\ \mathrm{DO}\ R_0 \leftarrow R_0 + 1\ \mathrm{END}$ が続き、深さは $1$ になります。 MultL は $R_0$ をクリアし、$R_2$ のループ内に $R_1$ のループを深さ $2$ でネストします。 @fig:prec-loop は、@prop:prec-arithmetic の再帰の横に階乗のプログラム FactL を設定します。その外側のループは $y$ の再帰であり、2 つの内側のループは乗算です。入力 $4$ では、$63$ 命令を実行します。外側のループの外側で $4$ を実行し、パス $y$ で $4 + y\bigl(1 + (y - 1)!\bigr)$ を実行します。これは、$y = 1, 2, 3, 4$ の $6$、$8$、$13$、および $32$ です。

::: figure fig:prec-loop {fig=f5-prec-loop width=1.0}
左は、深さ $3$ の LOOP プログラム FactL。外側のループの$y$を通過する前に、$R_0 = (y - 1)!$。このパスは、$1$ を $R_2$ に追加して $R_2 = y$、$R_0$ を $R_3$ に保存し、$R_0$ をクリアして、$R_3$ を $R_0$ に $R_2$ 回追加して、$R_0 = y \cdot (y - 1)! = y!$ とします。そうです、プログラムが従う再帰と、入力 $4$ をそれぞれ通過した後のレジスタ $R_2$ および $R_0$ です。実行では、$63$ 命令が実行されます。
:::

## LOOP は原始的な再帰関数を計算します

::: theorem thm:prec-loop (LOOP programs and primitive recursion) {lean="none: this library has no LOOP programs yet"}
関数 $f \colon \mathbb{N}^k \to \mathbb{N}$ は、何らかの LOOP プログラムがそれを計算する場合に限り、プリミティブ帰納的です。
:::

::: proof
*原始帰納関数には LOOP プログラムがあります。* 項の帰納法により、アリティ $k$ の各項 $t$ に対して、$t$ を計算し、さらに $R_1, \dots, R_k$ をそのままにするプログラム $P_t$ を構築します。 $P_t$ でレジスタに $R_0, \dots, R_{m_t}$ という名前を付けます。

- $\operatorname{zero}$ は $R_0 \leftarrow 0$ です。 $\operatorname{succ}$ は $R_0 \leftarrow R_1$、$R_0 \leftarrow R_0 + 1$ です。 $\operatorname{proj}^k_i$は$R_0 \leftarrow R_i$です。
- プログラム $P$ を特定のレジスターでサブルーチンとして実行するには、そのレジスターの名前を新しいものに変更し、すべてクリアします。名前を変更した $R_1, \dots, R_k$ に引数をコピーし、プログラムを実行して、名前を変更した $R_0$ を値が必要な場所にコピーします。クリアすると、以前にレジスタに渡されたものがすべて、@def:prec-loop-program からの実行と同じようにサブルーチンが開始されます。
- $g \circ (f_1, \dots, f_l)$ の場合: $P_{f_1}, \dots, P_{f_l}$ を $R_1, \dots, R_k$ のサブルーチンとして実行し、その値を新しいレジスタ $S_1, \dots, S_l$ に保存します。次に、$S_1, \dots, S_l$ でサブルーチンとして $P_g$ を実行し、値を $R_0$ に設定します。
- アリティ $k + 1$ の $\operatorname{Rec}(f, g)$ の場合: $P_f$ を $R_1, \dots, R_k$ のサブルーチンとして実行し、その値を新しいレジスタ $H$ に渡します。新しいレジスタ $Y \leftarrow 0$ を設定します。それから
$$ \mathrm{LOOP}\ R_{k + 1}\ \mathrm{DO}\ \ H \leftarrow P_g(R_1, \dots, R_k, Y, H);\ \ Y \leftarrow Y + 1\ \ \mathrm{END}, $$
ここで、本体の最初の命令は $P_g$ をサブルーチンとして実行します。最後に$R_0 \leftarrow H$。ループは $y = x_{k + 1}$ パスを作成し、パス $i$ の後に帰納法により $H = h(x, i)$ および $Y = i$ を作成します。フォーム $\operatorname{Rec}(a, g)$ は、$H \leftarrow 0$ および $a$ 命令 $H \leftarrow H + 1$ で始まります。

いずれの場合も、プログラムは $R_0$ と新しいレジスターにのみ書き込むため、$R_1, \dots, R_k$ は変更されません。

*LOOP プログラムは原始的な再帰関数を計算します。* $P$ で $f$ を計算させ、$R_0, \dots, R_m$ の中のレジスターのみを $m \ge k$ で名前付けさせます。レジスタ値 $r = (r_0, \dots, r_m)$ のベクトルを書き込み、$P(r)$ を $r$ から $P$ の実行の終了時のベクトルとします。 $P$ の帰納法により、$m + 1$ 引数の関数である各コンポーネント $r \mapsto P(r)_j$ が原始帰納的であることを示します。

- 3 つの単純な命令は、1 つのコンポーネントを $0$、$r_i + 1$、または $r_j$ に変更し、他のコンポーネントは保持します。各コンポーネントは投影、定数、または投影の後継です。
- 空のプログラムはすべてのコンポーネントを保持するため、各コンポーネントは投影になります。
- $n \ge 2$ を含むリスト $I_1 \cdots I_n$ は、$I_1$ を実行してから残りを実行するため、結果の各コンポーネントはパーツのコンポーネントの合成になります。
- $\mathrm{LOOP}\ R_i\ \mathrm{DO}\ Q\ \mathrm{END}$ の場合、$Q$ にプリミティブ再帰コンポーネント $q_0, \dots, q_m$ を持たせます。 @prop:prec-coding、$c(r) = \operatorname{code}(r_0, \dots, r_m)$ を使用して、ベクトルを 1 つの数値としてコーディングします。反復 $G(r, 0) = c(r)$ と
$$ G(r, t + 1) = \operatorname{code}\bigl(q_0(e_1, \dots, e_{m + 1}), \dots, q_m(e_1, \dots, e_{m + 1})\bigr), \quad e_j = \operatorname{entry}(G(r, t), j), $$
は原始帰納であり、$t$ の帰納法により、$G(r, t)$ は $r$ から $t$ 回実行する $Q$ のコードになります。ループは $Q$ を正確に $r_i$ 回実行するため、その結果にはプリミティブ帰納的なコンポーネント $\operatorname{entry}(G(r, r_i), j + 1)$ が含まれます。

つまり、$f(x) = P(0, x_1, \dots, x_k, 0, \dots, 0)_0$、投影を含む $P$ のコンポーネントと定数 $0$ の合成です。
:::

2 つの方向は変換であり、構造が維持されます。再帰はループになり、ループは再帰になります。 LOOP プログラムは項よりも作成が簡単で、項は帰納法によって推論するのが簡単です。

## 奥行き

AddL のように、深さ $1$ のループが追加されます。 MultL と同様に、深さ $2$ を乗算すると、すでに $2^x$ が得られます。プログラム Pow2L は、$R_0 \leftarrow 1$ を設定し、その後、$x$ 倍して、$R_0$ を $R_2$ にコピーし、内部ループによって $R_2$ を $R_0$ に加算します。深さ $3$ はパワーの塔を与えます。 Meyer と Ritchie は、LOOP プログラムを深さによって分類し、プログラムの深さが、計算する関数の成長速度と、その実行にかかる時間 [@meyer1967] を制限することを示しました。深さが深くなると、厳密にはより多くの機能が提供されます。 @sec:prec-ackermann は、固定深さごとに拡張する機能を備え、反対側からも同様の拡張に対応します。

::: check chk:prec-loop
1. プログラム $R_0 \leftarrow R_1$、$\mathrm{LOOP}\ R_1\ \mathrm{DO}\ R_0 \leftarrow R_0 + 1\ \mathrm{END}$ は何を計算しますか?本体にも $R_1 \leftarrow R_1 + 1$ が含まれていたらどうなるでしょうか?
2. $\operatorname{pred}(x)$ に対して深さ $1$ の LOOP プログラムを作成します。 (ヒント: カウンタの最後の 2 つの値を保持します。)
3. 入力 $0$、$1$、および $2$ での FactL の命令をカウントします。
:::
