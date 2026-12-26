---
title: 「ジラールの定理」
---

このセクションでは、すべての型付き用語がその型の解釈に依存することを証明し、強力な正規化を推定します。証明は、@sec:stlc-tait のステップ 2 からステップ 4 に従い、$\forall$ のルールごとに 1 つのケースを使用します。

## 適切性

${\to}\mathrm{I}$ の場合は、候補に対して第 2 章の抽象化に関する補題が必要です。

::: lemma lem:girsn-abstraction (矢印内の抽象化)
$R$と$S$を候補とする。すべての $N \in R$ に対して $P[x := N] \in S$ の場合、$\lambda x.P \in R \to S$。
:::

::: proof
@lem:stlc-abstraction の証明では、$\mathrm{Red}_A$、$\mathrm{Red}_B$、および @lem:stlc-subst-step に対して CR1、CR2、および CR3 のみを使用します。 $R$ と $S$ をそれぞれの位置に置くと、補題が証明されます。
:::

::: lean lem:girsn-abstraction
:::

@thm:stlc-tait と同様に、このステートメントでは、@sec:stlc-tait の $M[\vec{x} := \vec{N}]$ とそのプロパティ @eq:stlc-simultaneous を同時に置換して、すべての自由変数の項を一度に配置します。

::: theorem thm:girsn-adequacy (適切性)
システムFの$x_1 : A_1, \dots, x_n : A_n \vdash M : B$をカリー風にしましょう。 $\rho$ を評価額とし、$i = 1, \dots, n$ を $N_i \in [\![A_i]\!]\rho$ とします。続いて$M[x_1 := N_1, \dots, x_n := N_n] \in [\![B]\!]\rho$。
:::

::: proof
導出による帰納法により、すべての評価 $\rho$ とすべてのリスト $\vec{N}$ が一度に計算されます。 $\Gamma = x_1 : A_1, \dots, x_n : A_n$にしましょう。

最後のルールが var の場合、$M = x_i$、$B = A_i$、および $M[\vec{x} := \vec{N}] = N_i \in [\![A_i]\!]\rho$。

最後のルールが ${\to}\mathrm{E}$ の場合、$M = P Q$ と $\Gamma \vdash P : C \to B$ および $\Gamma \vdash Q : C$。帰納法仮説により $P[\vec{x} := \vec{N}] \in [\![C]\!]\rho \to [\![B]\!]\rho$ と $Q[\vec{x} := \vec{N}] \in [\![C]\!]\rho$ が得られるため、その適用 $M[\vec{x} := \vec{N}]$ は $[\![B]\!]\rho$ になります。

最後のルールが ${\to}\mathrm{I}$ の場合、$M = \lambda y.P$ と $B = C \to D$ は $\Gamma, y : C \vdash P : D$ となります。ここで、$y$ は、各 $x_i$ とは異なり、$N_i$ 内で自由になるように名前が変更されます。各 $N \in [\![C]\!]\rho$、@eq:stlc-simultaneous、およびリスト $\vec{N}, N$ による帰納仮説により、$P[\vec{x} := \vec{N}][y := N] \in [\![D]\!]\rho$ が得られます。 $[\![C]\!]\rho$ と $[\![D]\!]\rho$ のセットは @thm:girsn-candidates による候補であるため、@lem:girsn-abstraction は $M[\vec{x} := \vec{N}] = \lambda y.P[\vec{x} := \vec{N}] \in [\![C \to D]\!]\rho$ になります。

最後のルールが ${\forall}\mathrm{I}$ の場合、$B = \forall X.A$ と $\Gamma \vdash M : A$ および $X \notin \operatorname{FTV}(\Gamma)$。 $R$を候補とします。評価額 $\rho$ と $\rho[X \mapsto R]$ は、各 $A_i$ の自由変数に一致するため、$N_i \in [\![A_i]\!]\rho[X \mapsto R]$ × @prop:girsn-substitution となります。帰納法仮説では、評価 $\rho[X \mapsto R]$ を使用すると、$M[\vec{x} := \vec{N}] \in [\![A]\!]\rho[X \mapsto R]$ が得られます。これはすべての $R$ に当てはまります。したがって、$M[\vec{x} := \vec{N}]$ は交差点 $[\![\forall X.A]\!]\rho$ にあります。

最後のルールが ${\forall}\mathrm{E}$ の場合、$B = A[X := C]$ と $\Gamma \vdash M : \forall X.A$。帰納法仮説により $M[\vec{x} := \vec{N}] \in [\![\forall X.A]\!]\rho$ が得られます。集合 $[\![C]\!]\rho$ は @thm:girsn-candidates による候補であるため、交差点の $R$ と @prop:girsn-substitution による $M[\vec{x} := \vec{N}] \in [\![A]\!]\rho[X \mapsto [\![C]\!]\rho] = [\![A[X := C]]\!]\rho$ のいずれかになります。
:::

::: lean thm:girsn-adequacy
:::

${\forall}\mathrm{E}$ の場合には、予測不能性が生じます。候補 $[\![C]\!]\rho$ は、$\forall X.A$ より大きい型、さらには $\forall X.A$ 自体の解釈である可能性があり、すべての候補に及ぶため、交差部分はそれをカバーします。 Tait の条項 @eq:girsn-tait-forall は、まさにこの時点で失敗しました。

@fig:girsn-adequacy は、最後のルールが $C = \mathrm{Nat}$ を取る $\vdash \lambda x.x : \mathrm{Nat} \to \mathrm{Nat}$ の導出の帰納法に従います。

::: figure fig:girsn-adequacy {fig=f7-girsn-adequacy width=1.0}
$\vdash \lambda x.x : \mathrm{Nat} \to \mathrm{Nat}$ の導出に関する妥当性 (判定ごとに 1 行)、そのルールと @thm:girsn-adequacy がそれを証明する事実。最初の 2 行は、候補 $R$ の $\rho[X \mapsto R]$ の下にあります。マークされた最後の行は、候補 $R = [\![\mathrm{Nat}]\!]\rho$ でのすべての $R$ の交差を使用します。これ自体がすべての候補の交差です。
:::

## 強力な正規化

::: theorem thm:girsn-girard (ジラールの正規化定理)
システム F で、チャーチやカリーのスタイルで型付けできるすべての用語は、強力に正規化されています。
:::

::: proof
$x_1 : A_1, \dots, x_n : A_n \vdash M : B$をカレー風にしましょう。 $\rho$ がすべての型変数を @prop:girsn-sn-candidate の候補である SN に送信します。各 $[\![A_i]\!]\rho$ は @thm:girsn-candidates による候補であるため、変数 $x_i$ が含まれます。 @thm:girsn-adequacy と $N_i = x_i$ を組み合わせると $M \in [\![B]\!]\rho$ が得られ、CR1 により $[\![B]\!]\rho \subseteq \mathrm{SN}$ が得られます。 Church のスタイルでの消去の派生から、Curry のスタイルでの消去された用語の派生。つまり、Church スタイルの用語 $M$ には $|M| \in \mathrm{SN}$ があり、$M$ は @lem:girsn-erasure によって強く正規化されています。
:::

::: lean thm:girsn-girard
:::

これは **ジラールの正規化定理**です。 @thm:sysf-church-rosser では、型付けされた各項には 1 つの正規形があり、すべてのリダクションはそれに到達します。したがって、@sec:sysf-encodings が発表したように、$\mathrm{Bool}$ の閉じた項は $\mathrm{true}$ または $\mathrm{false}$ に減少し、2 つの型付き項は正規形が等しい場合に正確に β に等しくなります。これはプログラムが決定できます。

## 最長の削減

定理によれば、$\nu(M)$ は型指定された用語ごとに定義され、それに制限はありません。 @sec:sysf-encodings のタイプ $\mathrm{Nat}$ は、$\nu$ の大きさを示します。 $\overline{n}$ に適用される消去された数字 $\overline{m}$ は、$n$ による乗算の $m$ 回の反復による、$m \ge 1$ の $n^m$ の数字です。 `Longest` は、メモ テーブルを使用してリダクトの再帰によって $\nu$ を計算するため、多くのリダクションが到達する用語が 1 回検索されます。

```go file=examples/F7/girsn/nu.go region=girsn-longest
// Longest computes ν(M) = 0 for a normal M, and ν(M) = 1 + max ν(M') over the
// one-step reducts M' of M. The memo table keeps ν of each term met, so a term
// that many reductions reach is searched once. Terms keeps the size of the table.
type Longest struct {
    memo   map[string]int
    active map[string]bool
    Limit  int // the largest number of terms to search
}

func NewLongest(limit int) *Longest {
    return &Longest{memo: map[string]int{}, active: map[string]bool{}, Limit: limit}
}

// Nu gives ν(m), or an error if a reduction of m comes back to a term on
// the current path, so that m is not strongly normalizing, or if the search
// meets more than Limit terms.
func (l *Longest) Nu(m *ulc.Term) (int, error) {
    k := ulc.Key(m)
    if v, ok := l.memo[k]; ok {
        return v, nil
    }
    if l.active[k] {
        return 0, fmt.Errorf("a cycle at %s", ulc.Show(m))
    }
    if len(l.memo)+len(l.active) >= l.Limit {
        return 0, fmt.Errorf("more than %d terms", l.Limit)
    }
    l.active[k] = true
    v := 0
    for _, n := range ulc.Reducts(m, false) {
        w, err := l.Nu(n)
        if err != nil {
            return 0, err
        }
        v = max(v, w+1)
    }
    delete(l.active, k)
    l.memo[k] = v
    return v, nil
}
```

`ExampleLongest` は、消去された $\overline{m}\,\overline{n}$ の $\nu$、通常の順序のステップ、およびメモ テーブル内の用語の数を与えます。

| $m$ | $n$ |値 $n^m$ | |通常の順序 |用語 |
|---|---|---|---|---|---|
| 1 | 0から3 | $n$ | 2 | 2 | 3 |
| 2 | 0 | 0 | 3 | 2 | 4 |
| 2 | 1 | 1 | 4 | 4 | 6 |
| 2 | 2 | 4 | 6 | 6 | 12 |
| 2 | 3 | 9 | 8 | 8 | 30 |
| 3 | 0 | 0 | 4 | 2 | 5 |
| 3 | 1 | 1 | 6 | 6 | 13 |
| 3 | 2 | 8 | 14 | 14 | 412 |

表では、$n \ge 1$ については、通常の順序で最長の削減が行われます。 $n = 0$ と $m \ge 2$ の場合はそうではありません。$\overline{0}$ は最初の引数を破棄し、通常の順序では、その中の redexes を短縮する前に破棄します。用語の数は、$\nu$ (@fig:girsn-longest) よりも速く増加します。 $\overline{3}\,\overline{3}$ という用語と $300000$ の制限を含むコマンド `girsn -nu` は、$175646$ 用語を検索した後、$\nu = 26$ を返します。これには数分かかります。

::: figure fig:girsn-longest {fig=f7-girsn-longest width=1.0}
$\overline{3}\,\overline{3}$ 行を追加してプロットされたテーブル。左、$\nu(\overline{m}\,\overline{n})$ 対 $n$ 対 $m = 1, 2, 3$。右側は、対数スケールでのリダクション グラフ内の項の数です。 $m = 3$ の場合、$n = 2$ から $n = 3$ まで、カウントは $412$ から $175646$ に進み、一方、$\nu$ は $14$ から $26$ に進みます。
:::
