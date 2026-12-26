---
title: 「再帰関数は計算可能です」
---

@def:murec-partial-recursive の各ルールは、プログラムからプログラムを構築する方法です。合成は一連の呼び出し、プリミティブ再帰は $y$ 回実行されるループ、最小化は値が $0$ になるまで実行されるループです。用語に続くコンパイラが残りの処理を行います。

::: algorithm alg:murec-compile (用語を登録プログラムにコンパイルする)
入力: $k$ 引数の部分再帰項 $t$。出力: $t$ の関数を計算するレジスタ プログラム。

1. $t$ の最後のルールに基づいて、$R_1, \dots, R_k$ に引数、$R_0$ に値を指定して、$t$ のマクロ プログラム $M$ を構築します。
- $\operatorname{zero}$: $\mathrm{halt}$; $\operatorname{succ}$: $\mathrm{copy}(1, 0)$、$\mathrm{inc}(0)$、$\mathrm{halt}$; $\operatorname{proj}^k_i$: $\mathrm{copy}(i, 0)$、$\mathrm{halt}$;
- $g \circ (f_1, \dots, f_l)$: $R_{k + j} \leftarrow F_j(R_1, \dots, R_k)$ を $j = 1, \dots, l$ に対して呼び出し、次に $R_0 \leftarrow G(R_{k + 1}, \dots, R_{k + l})$ および $\mathrm{halt}$ を呼び出します。ここで、$F_j$ および $G$ は、$f_j$ および $g$ からコンパイルされたプログラムです。
- $\operatorname{Rec}(f, g)$、$R_k$ の $y$、カウンター $c = k + 1$、および値 $h = k + 2$:
1.$R_h \leftarrow F(R_1, \dots, R_{k - 1})$
2.$\mathrm{dec}(k, 6)$
3.$R_h \leftarrow G(R_1, \dots, R_{k - 1}, R_c, R_h)$
4.$\mathrm{inc}(c)$
     5. go to 2
6. $\mathrm{copy}(h, 0)$
7. $\mathrm{halt}$
- $\operatorname{Mu}(f)$、候補 $y = k + 1$ と値 $v = k + 2$:
1.$R_v \leftarrow F(R_1, \dots, R_k, R_y)$
2.$\mathrm{dec}(v, 5)$
3.$\mathrm{inc}(y)$
     4. go to 1
5.$\mathrm{copy}(y, 0)$
6. $\mathrm{halt}$
2. $M$ を @alg:rgm-expand で拡張したものを返します。新しいレジスタには、$R_k$ 以降、および $M$ が指定する各レジスタの後に番号が付けられます。
:::

```go file=examples/F5/mu/compile.go region=compile
// Macro returns the macro program of Chapter 1 that computes t, with the
// arguments in R1, ..., Rk and the value in R0 (alg:murec-compile). Each
// part of t is compiled first and called with a line R := f[...]; the
// registers past Rk hold the values of the parts, the counter of a
// recursion and the candidate y of a search.
func Macro(t *Term) regm.MacroProgram {
    k := t.Arity()
    L, H, I, D := regm.L, regm.H, regm.I, regm.D
    args := func(n int) []int { // the registers 1, ..., n
        a := make([]int, n)
        for i := range a {
            a[i] = i + 1
        }
        return a
    }
    switch t.Kind {
    case KZero: // R0 is 0 at the start
        return regm.MacroProgram{L(H())}
    case KSucc:
        return regm.MacroProgram{regm.CopyL(1, 0), L(I(0)), L(H())}
    case KProj:
        return regm.MacroProgram{regm.CopyL(t.I, 0), L(H())}
    case KComp: // R(k+j) := f_j(x), then R0 := g(R(k+1), ..., R(k+l))
        var m regm.MacroProgram
        var ys []int
        for j, f := range t.Sub[1:] {
            m = append(m, regm.CallL(k+1+j, Compile(f), args(k)...))
            ys = append(ys, k+1+j)
        }
        return append(m, regm.CallL(0, Compile(t.Sub[0]), ys...), L(H()))
    case KRec: // y in R(k), the counter c in R(k+1), h in R(k+2)
        c, h := k+1, k+2
        step := append(args(k-1), c, h)
        return regm.MacroProgram{
            regm.CallL(h, Compile(t.Sub[0]), args(k-1)...), // 1: h := f(x)
            L(D(k, 6)), // 2: if y = 0 go to 6, else y := y - 1
            regm.CallL(h, Compile(t.Sub[1]), step...), // 3: h := g(x, c, h)
            L(I(c)),          // 4: c := c + 1
            regm.GotoL(2),    // 5
            regm.CopyL(h, 0), // 6: R0 := h
            L(H()),           // 7
        }
    default: // KMu: the candidate y in R(k+1), the value v in R(k+2)
        y, v := k+1, k+2
        return regm.MacroProgram{
            regm.CallL(v, Compile(t.Sub[0]), append(args(k), y)...), // 1: v := f(x, y)
            L(D(v, 5)),       // 2: if v = 0 go to 5
            L(I(y)),          // 3: y := y + 1
            regm.GotoL(1),    // 4
            regm.CopyL(y, 0), // 5: R0 := y
            L(H()),           // 6
        }
    }
}

// Compile returns the register program of t: the expansion of Macro(t),
// with the fresh registers after the k arguments of t.
func Compile(t *Term) regm.Program {
    return regm.ExpandK(Macro(t), t.Arity())
}
```

$M$ が指定するレジスターの数が少ない場合でも、ステップ 2 の新しいレジスターは $R_k$ の後に来る必要があります。 $\operatorname{proj}^3_2$ のプログラム $\mathrm{copy}(2, 0)$、$\mathrm{halt}$ は、$R_0$ と $R_2$ のみを指定します。その拡張で $z = R_3$ が決して増加しないレジスターとして取られた場合、3 番目の引数は $z$ に到達し、「go to」は失敗します。パッケージ `regm` の関数 `ExpandK` では、引数の数が考慮されます。

::: theorem thm:murec-recursive-computable (Partial recursive functions are computable) {lean="none: the proof needs register programs for minimization and composition, which this library has not stated yet"}
すべての部分再帰関数は、@def:rgm-computable の意味で計算可能です。 @alg:murec-compileのプログラムが計算します。
:::

::: proof
$t$ という用語の帰納法により。 $k$ を引数の数とします。ステップ 1 のマクロ プログラム $M$ が $t$ の関数を計算することを示します。 @prop:rgm-macro は、$R_k$ の後の新しいレジスターを使用して、その拡張に同じものを与えます。帰納法仮説では、部品からコンパイルされたプログラム $F$、$G$、$F_j$ が部品の機能を計算するとします。 $R_s \leftarrow F(\dots)$ 呼び出しは、$F$ が停止しない場合は永久に実行され、そうでない場合は、$R_s$ を値に設定し、$M$ の他のレジスターを変更しません。

初期関数: $R_0$ は最初は $0$、$\mathrm{copy}(i, 0)$ は $x_i$ を $R_0$ に置き、$\mathrm{copy}(1, 0)$、$\mathrm{inc}(0)$ は $x_1 + 1$ を置きます。コンポジット: これは @prop:rgm-macro のマクロ プログラム、パート 2 で、@prop:murec-composition-partial のパート 1 で必要なように、すべての $f_j(x)$ と $g$ が定義されたときに正確に停止します。

再帰: $x = (x_1, \dots, x_{k - 1})$ と $y = x_k$ とします。 $f(x)$ が未定義の場合、行 1 は永久に実行され、$h(x, y)$ は @prop:murec-composition-partial のパート 2 によって未定義になります。それ以外の場合、1 行目の後には $R_h = h(x, 0)$ と $R_c = 0$ があります。 2 行目から 5 行目のループで、$R_c = i$、$R_h = h(x, i)$、$R_k = y - i$ を含む $i < y$ パスが作成されたとします。 2 行目は $R_k$ から $1$ を減算し、3 行目は $R_h = g(x, i, h(x, i)) = h(x, i + 1)$ が定義されている場合は $R_h = g(x, i, h(x, i)) = h(x, i + 1)$ で終了し、定義されていない場合は永久に実行されます。したがって、$i$ の帰納法により、$h(x, y)$ が定義されている場合、プログラムは $R_k = 0$ および $R_h = h(x, y)$ の行 2 に到達し、それ以外の場合は永久に実行されます。 $R_k = 0$ の場合、2 行目は 6 行目にジャンプし、$h(x, y)$ が $R_0$ になります。

最小化: 1 ～ 4 行目のループの $i$ を通過する前に、$R_y = i$。 $f(x, i)$ が未定義の場合、行 1 は永久に実行され、それ以外の場合は $R_v = f(x, i)$ が設定されます。 $f(x, i) = 0$ の場合は 2 行目は 5 行目にジャンプし、それ以外の場合は 3 行目と 4 行目は $i + 1$ で続行します。したがって、プログラムは、$f(x, y) = 0$ および $f(x, i)$ が定義され、$i < y$ がゼロ以外の $y$ が存在し、次に $R_0$ にそのような $y$ が最も少ない場合に正確に停止します。 @def:murec-minimizationです。
:::

@fig:murec-compile は、乗算プログラム $\operatorname{mult} = \operatorname{Rec}(\operatorname{zero}, \operatorname{add} \circ (\operatorname{proj}^3_1, \operatorname{proj}^3_3))$ をブロックごとに示します。コンパイルされたプログラムは長いです。各呼び出しはレジスタのブロックをクリアしてその引数をコピーし、呼び出しは用語が存在するところまでネストされます。この表には、マクロ プログラムの行と拡張の命令とレジスタが 5 つの項にわたってリストされています。また、指定された引数での実行手順と、同じ引数での @alg:murec-eval の呼び出しもリストされています。

::: figure fig:murec-compile {fig=f5-murec-compile width=1.0}
$x \cdot y$の用語をコンパイルしたレジスタプログラム。マクロ プログラムには 7 行があります。各行は単純な命令のブロックに展開されます。 1 行目 $R_4 \leftarrow \operatorname{zero}(R_1)$ は、$1$ から $23$ までの命令です。 3 行目、ステップ $G = \operatorname{add}(\operatorname{proj}^3_1, \operatorname{proj}^3_3)$ の呼び出し $R_4 \leftarrow G(R_1, R_3, R_4)$ は、命令 $25$ から $571$ です。テスト $\mathrm{dec}(2, 6)$ は命令 $24$、カウンターは $572$、ジャンプ バックは $573$、最終コピーは $574$ から $582$、$\mathrm{halt}$ は $583$ です。
:::

|用語 |引数 |値 |行 |指示 |レジスタ |ステップ |呼び出し |
| --- | --- | --- | --- | --- | --- | --- | --- |
| $\operatorname{add}$ | $3, 2$ | | | | $28$ | $846$ | $8$ |
| $\operatorname{mult}$ | $3, 2$ | | | | $57$ | $2\,440$ | $21$ |
| $\operatorname{pred}$ | $3$ | | | | $29$ | $509$ | $8$ |
| $\dot -$ | $3, 2$ | | | | $53$ | $1\,591$ | $21$ |
| $\lfloor \sqrt{\cdot} \rfloor$ | $10$ | | | | $175$ | $126\,673$ | $604$ |

$\operatorname{add}$ のプログラムには、第 1 章のプログラム Add に $7$ があるところに $215$ 命令があり、Add が $3, 2$ (@prop:rgm-add) で $3 \cdot 3 + 3 \cdot 2 + 2 = 17$ をとるところに $846$ ステップがかかります。この用語に従ったコンパイラは、正しいことを証明するのは簡単ですが、実行すると無駄が生じます。定理は何らかのプログラムが存在することだけを必要とします。

::: check chk:murec-compile
1. @alg:murec-compileのマクロプログラムを$\operatorname{Mu}(\operatorname{proj}^2_2)$に書きます。何を計算するのでしょうか?
2. $\operatorname{Rec}(f, g)$ のプログラムで、カウンター $R_c$ が $\mathrm{clear}$ なしで $0$ から始まるのはなぜですか?
3. $\operatorname{Mu}(f)$ のプログラムの 1 行目で、$R_v$ を $0$ にする必要がないのはなぜですか?
:::
