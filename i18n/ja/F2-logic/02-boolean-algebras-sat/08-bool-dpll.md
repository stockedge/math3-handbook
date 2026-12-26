---
title: DPLL アルゴリズム
---

真理値表は、すべての $2^n$ 割り当てを試行します。一度に 1 つの変数を設定する検索は、句が false になるとすぐに停止することができ、多くの場合、推測の代わりに変数の値を推定できます。これは、1960 年 [@davis1960] の M. Davis と H. Putnam の手順のアイデアを、1962 年 [@davis1962] の M. Davis、G. Logemann、D. Loveland の形式で示したもので、4 つの名前にちなんで **DPLL アルゴリズム** と呼ばれます。現在使用されているソルバーは、そこから発展したものです。

## 3つのルール

句のセット $S$ とリテラル $\ell$ の場合、$\ell$ が true になったときに $S$ に残るものを $S|_\ell$ とします。$\ell$ を含む各句を削除し、他の各句から $\overline{\ell}$ を削除します。 $\ell$ の変数は $S|_\ell$ には発生しません。 $w(\ell) = 1$ を伴う代入 $w$ は、$S|_\ell$ を満たす場合に、正確に $S$ を満たします。

1. $S$ に単位節 $\{\ell\}$ が含まれる場合、$S$ を満たす各代入により $\ell$ が真になるため、$S|_\ell$ が満たされる場合に $S$ が正確に満たされます。ユニット句 $\{\ell\}$ が存在する限り、そのユニット句の $S$ を $S|_\ell$ に置き換えることは、**ユニットの伝播**です。
2. $\overline{\ell}$ が句に出現しない場合、リテラル $\ell$ は $S$ 内で純粋になります。この場合、$S|_\ell$ は $S$ のサブセットであり、$S|_\ell$ を満たす代入は、$\ell$ が true にされてから $S$ を満たす場合にも引き続き当てはまります。したがって、$S|_\ell$ が満たされる場合、$S$ はまさに満たされます。
3. 各リテラル $\ell$ について、$S|_\ell$ または $S|_{\overline{\ell}}$ が満たされる場合、$S$ は正確に満たされます。これが分裂です。

最初の 2 つのルールでは何も失われず、検索のコストもかかりません。 3 番目のルールのみが推測されます。

::: algorithm alg:bool-dpll (DPLL)
1. $S$ には単位句 $\{\ell\}$ または純粋なリテラル $\ell$ があります: $S$ を $S|_\ell$ に置き換え、$\ell$ を true に設定します
2. $S$ が空の場合: "satisfiable" を返します
3. $S$ に空の句が含まれている場合: "unsatisfiable" を返します
4. $S$ のリテラル $\ell$ を選択します。 $S|_\ell$ の DPLL が "satisfiable" を返す場合: "satisfiable" を返す
5. $S|_{\overline{\ell}}$ で DPLL の答えを返します
:::

::: proposition prop:bool-dpll-correct (DPLL の正しさ)
句の各有限集合 $S$ で、@alg:bool-dpll は停止し、$S$ が充足可能である場合に正確に「充足可能」を返します。答え「satisfiable」に到達する途中で true に設定されるリテラルは、他の変数の値とともに、$S$ を満たす割り当てを与えます。
:::

::: proof
$S$ の変数の番号 $n$ に対する強力な帰納法によって。 $S$ を $S|_\ell$ に置き換えるたびに変数が削除されるため、ステップ 1 は最大 $n$ 回のラウンド後に終了し、ルール 1 および 2 により、答えは変わりません。結果が空の場合は、各代入によって満たされます。空の句が含まれている場合、それを満たす代入はありません。それ以外の場合、ステップ 4 と 5 は変数の少ないセットに対して DPLL を呼び出し、仮説による正しい答えが得られ、ルール 3 は $S$ の答えが正しいことを示します。各ステップで真となるリテラルのセットは、そのステップで削除された句を満たし、2 番目の要求が得られます。
:::

## ランニング

@fig:bool-opening の 6 つの句を考えてみましょう。
$$ p \vee q, \quad \neg p \vee r, \quad \neg p \vee \neg r, \quad \neg q \vee s, \quad \neg q \vee \neg s \vee r, \quad q \vee \neg r \vee s. $$
単位節はなく、各変数は正と負の両方で出現するため、純粋なリテラルは存在しません。 $p$ で分割します。 $p$ が true の場合、最初の句はなくなり、次の 2 つの句は $r$ および $\neg r$ になります。ユニットの伝播により $r$ が true に設定され、$\neg r$ が空の句になり、この分岐は失敗します。 $p$ が false の場合、最初の句はユニット句 $q$ になり、次の 2 つは消えます。ユニット伝播は $q$ を true に設定し、$s$ および $\neg s \vee r$ 句を残します。 $s$ を true に設定して $r$ を残し、次に $r$ を true に設定して節を残しません。答えは、$p = 0$ と $q = r = s = 1$ で「満足」です。実行では 1 つの推測を行い、DPLL を 3 回呼び出します。

プログラムの例/F2/sat は @alg:bool-dpll に続きます。句を整数リテラルのスライスとして保持し、`v` はこれまでに設定された値を記録します。 `assign(c, l, v)` は $S|_\ell$ を計算し、`v` で $\ell$ を true に設定します。

```go file=examples/F2/sat/dpll.go region=dpll
st.Calls++
for {
    if len(c) == 0 {
        return true // no clause is left: each clause is satisfied
    }
    l, ok := Lit(0), false
    for _, cl := range c {
        if len(cl) == 0 {
            return false // an empty clause: this branch fails
        }
        if len(cl) == 1 {
            l, ok = cl[0], true // a unit clause
        }
    }
    if !ok {
        l, ok = pure(c)
    }
    if !ok {
        break
    }
    c = assign(c, l, v) // unit propagation, or a pure literal
}
l := c[0][0] // split on a literal of the first clause
w := append([]int{}, v...)
if dpll(assign(c, l, w), w, st) {
    copy(v, w)
    return true
}
return dpll(assign(c, -l, v), v, st)
```

パッケージのテストでは、最大 12 個の変数を含むランダムな数式について、examples/F2/formula の真理値表と照合して DPLL をチェックします。彼らはそれを @alg:bool-cnf の CNF と Tseitin 変換で実行し、Horn 式の DPLL に対してマーキング アルゴリズムをチェックします。

## ハード入力

鳩の穴の原則では、$n + 1$ の鳩は、各穴に最大 1 羽の鳩が入る $n$ の穴には収まらない (@cor:card-pigeonhole) ということです。 CNF として、「鳩 $i$ が穴 $j$ に座っている」を変数 $x_{ij}$ として、条項の集合 $P_n$ となります。
$$ x_{i1} \vee \dots \vee x_{in} \quad (1 \leq i \leq n + 1), \qquad \neg x_{ij} \vee \neg x_{kj} \quad (1 \leq j \leq n, \ 1 \leq i < k \leq n + 1). $$
最初の条項は各鳩を穴に入れ、次の条項は 2 羽の鳩を 1 つの穴に入れないようにします。 $P_n$ は満足できず、$n(n + 1)$ 変数があります。 $P_n$ では、上記のプログラムは $n \leq 8$ に対して $2 \cdot n! - 1$ 呼び出しを行い、その時間は同じように増加します (@fig:bool-pigeonhole)。 $n = 8$ の場合、80639 回の呼び出しが行われます。

::: figure fig:bool-pigeonhole {fig=f2-bool-pigeonhole width=0.5}
$n$ の鳩の穴式 $P_n$ での DPLL の呼び出し数 (1 ～ 8) (対数スケール)。examples/F2/sat で測定されます。カウントは $2 \cdot n! - 1$: 1、3、11、47、239、1439、10079、および 80639 です。時間は、$n \leq 2$ のマイクロ秒から $n = 8$ の 7 秒まで増加します。
:::

これはリテラルの選択の弱点ではありません。 A. Haken は 1985 年に、決議 (2 つの条項を組み合わせたルール) による $P_n$ の各反論には、$n$ [@haken1985] で指数関数的に多くのステップがあることを証明しました。満足できない DPLL の実行は、ほぼ同じサイズの解決策の反論に変わる可能性があるため、分割の順序に関係なく、$P_n$ での各 DPLL の実行には指数関数的な時間がかかります。

最新のソルバーは、失敗した各分岐からの新しい節の学習、次の変数の選択ルール、および再起動を DPLL に追加します。彼らはハードウェアとソフトウェアのチェックからの多くの大規模な入力を解決しますが、鳩の巣式は彼らにとって依然として困難です。

::: check chk:bool-dpll
1. $S = \{p \vee q, \ \neg p \vee r, \ \neg q \vee \neg r\}$ の $S|_p$ を計算します。
2. $\{p \vee \neg q, \ \neg q \vee r, \ q \vee \neg r\}$ で純粋なリテラルはどれですか?
3. $P_2$ には節がいくつありますか?
:::
