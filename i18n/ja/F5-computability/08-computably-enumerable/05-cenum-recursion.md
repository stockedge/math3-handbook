---
title: 再帰定理
---

コンパイラ、オプティマイザ、およびプログラムにカウンタを挿入するプログラムは、プログラムからプログラムへの合計計算可能なマップ $f$ です。それぞれ、プログラムが計算する関数を変更する可能性があります。 **クLeanの再帰定理** によれば、それらのそれぞれは、あるプログラムの機能を変更せずに残す [@kleene1938]。

::: theorem thm:cenum-recursion (クリーンの再帰定理)
計算可能な合計 $f \colon \mathbb{N} \to \mathbb{N}$ ごとに、$\varphi_{f(e)} = \varphi_e$ を含む $e$ が存在します。
:::

::: lean thm:cenum-recursion
:::

このような $e$ は、$f$ の *固定点* です。これは数値の固定点ではなく、関数の固定点です。$f(e) = e + 1$ には固定数がありませんが、その固定点 $e$ のそれぞれには、同じ機能を持つ $P_e$ と $P_{e + 1}$ があります。

::: proof
$P_c$ を、$(x, y)$ で $x$ で $P_x$ を実行し、出力 $z$ で停止した場合は $y$ で $P_z$ を実行する 2 つの入力のプログラムとします。合計を @thm:halt-smn で計算できる $d(x) = s^1_1(c, x)$ とします。それから
$$ \varphi_{d(x)} = \varphi_{\varphi_x(x)} \quad \text{whenever } \varphi_x(x) \downarrow . $$ {#eq:cenum-d}
複合 $f \circ d$ は合計であり、計算可能です。 $v$ をそのインデックスとします。次に、$\varphi_v(v) = f(d(v))$ が定義され、@eq:cenum-d は $\varphi_{d(v)} = \varphi_{f(d(v))}$ になります。したがって、$e = d(v)$ は固定小数点です。
:::

@fig:cenum-recursion は 3 つのプログラムを描画します。プログラム $P_{d(x)}$ は、第 5 章 (@thm:lcalc-fixed-point) のコンビネータ $\mathsf{Y}$ 内の用語 $x \, x$ と同様に、コードとデータとして $x$ を 2 回使用します。関数 $f$ は $F$ の役割を果たし、関数 $v$ は $\lambda x.\, F (x x)$ の役割を果たします。 $e = d(v)$ は $\mathsf{Y} F$ の類似品です。

::: figure fig:cenum-recursion {fig=f5-cenum-recursion width=1.0}
証明の3つのプログラム。 $y$ 上の $P_{d(x)}$ は、$x$ 上で $P_x$ を実行し、それから出力されるプログラム $P_z$ を実行します。 $x$ 上の $P_v$ は $f(d(x))$ を出力します。 $y$ 上の固定小数点 $e = d(v)$ は、$v$ 上で $P_v$ を実行し、$f(e)$ を出力してから、$y$ 上で $P_{f(e)}$ を実行します。
:::

固定点は一意ではありません。各 $\operatorname{pad}^k(v)$ は $f \circ d$ (@prop:halt-padding) のインデックスでもあるため、各 $d(\operatorname{pad}^k(v))$ は固定小数点です。関数 $d$ は単射 (@exr:halt-smn-length) であり、$v < \operatorname{pad}(v) < \cdots$ であるため、$f$ は無限に多くの固定点を持ちます。

証明は、$f$ のインデックスから固定小数点を計算するアルゴリズムです。

::: algorithm alg:cenum-fixed-point (変換の不動点)
1. 入力: 計算可能な合計 $f$ のインデックス $a$
2. $c$ を、$(x, y)$ で $x$ で $P_x$ を実行し、出力 $z$ で $y$ で $P_z$ を実行するプログラムとします。
3. $v$ を、@thm:halt-smn によって $a$ から計算された $x \mapsto f(s^1_1(c, x))$ のインデックスとします。
4. $e = s^1_1(c, v)$を返す
:::

Go 関数 `FixedPoint` は、プログラムが Go 値であり、s-m-n 定理がクロージャーを構築するモデルで @alg:cenum-fixed-point を実行します。

```go file=examples/F5/ce/fixed.go region=fixed
v := &Prog{Name: "v", Run: func(x Val, fuel *int) (Val, bool) {
    xp, isProg := x.(*Prog)
    if !isProg {
        return nil, false
    }
    return f(Diag(xp)), true
}}
return Diag(v)
```

ここで、`Diag` は $d(x)$ をビルドします。 $f$ が、$0$ を $1$ に、$n > 0$ を $n \cdot p(n - 1)$ にマップするプログラムにプログラム $p$ を送信します。次に、固定小数点 $e$ が階乗を計算し、テストで $e(5) = 120 = f(e)(5)$ がチェックされます。モデル内のプログラムは自分自身を名前で呼び出すことはありませんが、再帰が発生します。 $p$ をプログラム $x \mapsto p(x) + 1$ に送信する $f$ の場合、固定小数点は $\varphi_e = \varphi_e + 1$ を満たす必要があるため、どこにも定義されておらず、その実行により取得した燃料がすべて消費されます。

第 7 章で発表したように、この定理はライスの定理の 2 番目の証明を与えます。

::: proof (@thm:rice-rice の再帰定理による)
$A$ を $a \in A$ と $b \notin A$ で設定したインデックスとし、$A$ が決定可能であるとします。 $x \in A$ を $f(x) = b$、$x \notin A$ を $f(x) = a$ とします。次に、$f$ は合計で計算可能であるため、固定小数点 $e$ を持ちます。 $e \in A$ の場合は、$\varphi_b = \varphi_e$ および $b \notin A$ になりますが、これはインデックス セットでは不可能です。 $e \notin A$ の場合は、$\varphi_a = \varphi_e$、$a \in A$ となりますが、やはり不可能です。
:::

Mathlib は、そのコードの定理を `Nat.Partrec.Code.fixed_point` として示します。計算可能なすべての `f` について、一部のコード `c` には `(f c).eval = c.eval` があります。

固定点はパラメータ内で一律に選択することもできます。

::: proposition prop:cenum-parameters (パラメータを使用した再帰定理)
計算可能な合計 $f \colon \mathbb{N}^2 \to \mathbb{N}$ ごとに、$y$ ごとに $\varphi_{n(y)} = \varphi_{f(n(y), y)}$ を含む計算可能な合計 $n$ が存在します。
:::

::: proof
$(y, x)$ の $P_b$ が $f(d(x), y)$ を出力し、$v(y) = s^1_1(b, y)$ が出力されるようにします。すると、$v(y)$ は $x \mapsto f(d(x), y)$ のインデックスになります。 $n(y) = d(v(y))$にしましょう。 @eq:cenum-d、$\varphi_{n(y)} = \varphi_{\varphi_{v(y)}(v(y))} = \varphi_{f(n(y), y)}$ による。
:::

::: lean prop:cenum-parameters
:::

クLeanの論文には別の形式があります。つまり、計算可能な部分的な $\psi(z, x)$ ごとに、$\varphi_e(x) \simeq \psi(e, x)$ (@exr:cenum-kleene1938) を含む $e$ が存在します。 Mathlib では `Nat.Partrec.Code.fixed_point₂` となります。これにより、プログラムが独自のインデックスを参照できるようになります。プログラムを定義するには、「$x$ で、$e$ を自分の番号にし、その後 ...」と書くと、定理により $e$ が得られます。

::: check chk:cenum-recursion
1. 定理を使わずに、$f = \operatorname{pad}$ の不動点を求めます。
2. $\varphi_{f(x)}$ がすべての $x$ の定数 $x$ である場合、$f$ の固定小数点 $e$ は何をしますか?
3. 定理では $f(e) = e$ では $e$ が得られないのはなぜですか?
:::
