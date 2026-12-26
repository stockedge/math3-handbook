---
title: セットとその補完物
---

C.E.のためのプログラムset $A$ は、$A$ のメンバーに対して有限時間内に「はい」と言い、他のメンバーに対しては沈黙します。 2 番目のプログラムが補数 $\overline{A} = \mathbb{N} \setminus A$ のメンバーに対して「はい」と答えた場合、2 つが一緒になって $A$ を決定します。ポストはこの観察を c.e. 理論の始まりとした。 [@post1944]を設定します。

補数が c.e である集合。 **共同研究者です。セット**。

::: theorem thm:cenum-complement (補定理)
$A \subseteq \mathbb{N}$ のセットは、$A$ と $\overline{A}$ が一致する場合にのみ決定可能です。したがって、決定可能な集合は、両方が c.e. である集合です。そしてco.e.
:::

::: lean thm:cenum-complement
:::

::: algorithm alg:cenum-decide (2人のリスターから決定)
1. 入力: $x$、$P_a$ および $P_b$ を $W_a = A$ および $W_b = \overline{A}$ でプログラム
2. $s = 0, 1, 2, \dots$の場合:
3. $x$ 上の $P_a$ の実行が $s$ ステップ内で停止した場合、$1$ を返します
4. $x$ 上の $P_b$ の実行が $s$ ステップ内で停止した場合、$0$ を返します
:::

::: proof (@thm:cenum-complement の)
$A$ が決定可能な場合、$\overline{A}$ も決定可能であり、決定可能なセットは c.e. です。逆に、$W_a = A$ と $W_b = \overline{A}$ とします。各 $x$ は $A$ と $\overline{A}$ の正確に 1 つに存在するため、$t$ のいくつかのステップの後、$x$ で実行されている 2 つのうち正確に 1 つが停止します。 @alg:cenum-decide は $s = t$ ステージで戻り、$x \in A$ の場合は $1$、そうでない場合は $0$ になります。したがって、$\chi_A$ を計算します。
:::

Go 関数 `Decide` は 2 つのリスターを受け取り、それぞれがステージで見つかったメンバーを与える関数です。 $x$ が 2 つのリストのいずれかに表示されるまで待機します。

```go file=examples/F5/ce/ce.go region=decide
for s := 0; s <= maxStage; s++ {
    if slices.Contains(in(s), x) {
        return true, s, true
    }
    if slices.Contains(out(s), x) {
        return false, s, true
    }
}
return false, maxStage, false
```

@fig:cenum-two-listers は偶数で実行します。第 1 章の HaltsIfEven のリストには、$5i + 1$ ステージで $2i$ がリストされています。 `examples/F5/ce` で定義されているそのミラー HaltsIfOdd は、ステージ $5i + 3$ で $2i + 1$ をリストします。これらのステージは、@alg:cenum-decide のステップ バジェット $s$ ではありません。 Go リスターは、$x$ での実行が $t$ ステップの後に停止するときに、ステージ $x + t$ に $x$ をリストするため、各ステージで試行できる実行数は有限になります。テスト `TestDecide` は、$x < 30$ ごとに答えとステージを確認します。

::: figure fig:cenum-two-listers {fig=f5-cenum-two-listers width=1.0}
2人のリストから偶数を決定します。上は、HaltsIfEven のリスターです。一番下は、HaltsIfOdd のリスターです。各マークは、その段階でリストされている番号 ($0$ から $20$) です。決定者は、$7$ について質問され、$7$ がリストの 1 つ、一番下の $18$ の段階に現れるまで待ち、「奇数」と答えます。
:::

停止セットは、最初のセットです。そして決められない。

::: proposition prop:cenum-k-ce ($K$ は c.e.です。そしてco-c.eではありません。)
$K$ および $K_0$ は c.e. です。そして決められない。したがって、$\overline{K}$ と $\overline{K_0}$ は C.E ではありません。
:::

::: proof
$K$ は $e \mapsto \Phi(e, e)$ のドメイン、および $K_0$ は $z \mapsto \Phi(\pi_1(z), \pi_2(z))$ のドメインです。どちらの関数も @thm:halt-universal で計算できます。どちらのセットも、@thm:halt-halting と @prop:rice-k-k0 では決定できません。 $\overline{K}$ が c.e の場合、@thm:cenum-complement は $K$ を決定可能にし、同じことが $K_0$ にも当てはまります。
:::

::: lean prop:cenum-k-ce
:::

$\overline{K}$ が c.e. ではないという事実独自の 1 行の証明があります。 $\overline{K} = W_a$の場合は$a \in W_a \iff a \in K \iff a \notin \overline{K} \iff a \notin W_a$。 Mathlib では、`ComputablePred.halting_problem_re` は停止が c.e. であると言い、`ComputablePred.halting_problem_not_re` はその否定が c.e. ではないと言います。

したがって、C.E.集合は補数の下では閉じられません。第 6 章で発表されているように、独自の番号で停止しないプログラムをリストするプログラムはありません。 F2 は、@sec:inc-road でこの事実を求めました。セットとその補集合がリスト可能な場合、セットは決定可能であり、停止したプログラムは決定不可能なリスト可能なセットを形成します。

$K$ は c.e. の上部にあります。セット。毎西$A$ には $A \le_1 K$ (@exr:rice-k-complete) が設定されています。 @prop:cenum-union では、これはリダクションによって説明を与えます。セットは c.e. です。まさにそれが $K$ に多対 1 に還元できるときです。

::: check chk:cenum-complement
1. 決定可能な集合の補数は c.e.ですか?
2. 入力 $x$ では、$x$ での 2 つの実行に関して、@alg:cenum-decide は何段階かかりますか?
3. $\{ e : \varphi_e(e) \text{ is undefined} \}$ は c.e.ですか?
:::
