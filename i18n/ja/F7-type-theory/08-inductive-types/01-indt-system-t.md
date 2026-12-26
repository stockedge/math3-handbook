---
title: 「ゲーデルのシステムT」
---

第 2 章は、単純に型付けされた λ 計算 (@sec:stlc-expressive) に自然数と再帰子を追加する微積分で終わりました。ゲーデルは 1958 年に算術 [@godel1958] を解釈するためにこれを使用しました。そのリカーサは、@sec:indt-recursor スキームの ℕ の場合であり、その動機は数値に依存しません。

::: definition def:indt-system-t (システムT)
**システム T** のタイプは、タイプ $A$ および $B$ の場合、$\mathbb{N}$ および $A \to B$ です。その項は、定数 $0$ および $S$ と、各型 $A$ のリカーサー $R_A$ を備えた、Church スタイルの単純に型付けされた λ 計算の項です。新しいルールは、
$$ \frac{}{\Gamma \vdash 0 : \mathbb{N}} \qquad \frac{\Gamma \vdash n : \mathbb{N}}{\Gamma \vdash S\,n : \mathbb{N}} \qquad \frac{\Gamma \vdash a : A \quad \Gamma \vdash g : \mathbb{N} \to A \to A \quad \Gamma \vdash n : \mathbb{N}}{\Gamma \vdash R_A\,a\,g\,n : A} $$
定数 $S$ および $R_A$ は、常にすべての引数とともに書き込まれます。 β ステップのほかに、リカーサには 2 つのステップがあります。
$$ R_A\,a\,g\,0 \to a, \qquad R_A\,a\,g\,(S\,n) \to g\,n\,(R_A\,a\,g\,n). $$
数字 $\underline{k}$ は、$S(S(\cdots(S\,0)))$ に $k$ 記号 $S$ を付けたものです。
:::

::: lean def:indt-system-t
:::

リカーサは、どの型でも基本的な再帰です。数値上では、$S$ ごとに 1 回展開され、結果は $g$ が何度も適用されます (@fig:indt-system-t)。前身は $\mathit{pred} = \lambda n{:}\mathbb{N}.R_{\mathbb{N}}\,0\,(\lambda k{:}\mathbb{N}.\lambda r{:}\mathbb{N}.k)\,n$、加算と乗算は @exr:indt-add-mul です。タイプ $\mathbb{N} \to \mathbb{N}$ のリカーサーは、行 $m + 1$ が行 $m$ の反復であるため、原始帰納的ではないアッカーマン関数を定義します。
$$ \mathit{ack} = \lambda m{:}\mathbb{N}.R_{\mathbb{N} \to \mathbb{N}}\,(\lambda n{:}\mathbb{N}.S\,n)\,(\lambda k{:}\mathbb{N}.\lambda f{:}\mathbb{N} \to \mathbb{N}.\lambda n{:}\mathbb{N}.R_{\mathbb{N}}\,(f\,\underline{1})\,(\lambda j{:}\mathbb{N}.\lambda r{:}\mathbb{N}.f\,r)\,n)\,m. $$

::: figure fig:indt-system-t {fig=f7-indt-system-t width=1.0}
自由変数 $a$ および $g$ を持つ、数字 3 のシステム T のリカーサー。 3 つのステップのそれぞれで、$R$ の引数から $S$ を 1 つ削除し、$g$ を 1 つ追加します。4 番目のステップでは、$R\,a\,g\,\underline{0}$ を $a$ に置き換えます。これにより、`ExampleNormalize` が出力するように、$g\,\underline{2}\,(g\,\underline{1}\,(g\,\underline{0}\,a))$ が得られます。
:::

`examples/F7/indt` の評価者はこれらの項を読み取り、その型をチェックして削減します。その根幹にあるステップは微積分の定義です。

```go file=examples/F7/indt/systemt.go region=indt-system-t
// Contract does the step at the root of m, if m is a redex, and names it.
func Contract(m *Term) (*Term, string, bool) {
    switch {
    case m.Kind == TApp && m.M.Kind == TLam: // (λx:A.b) n → b[x := n]
        return subst(m.M.Name, m.N, m.M.M), "β", true
    case m.Kind == TRec && m.K.Kind == TZero: // R a g 0 → a
        return m.M, "ι", true
    case m.Kind == TRec && m.K.Kind == TSucc: // R a g (S n) → g n (R a g n)
        n := m.K.M
        r := &Term{Kind: TRec, M: m.M, N: m.N, K: n}
        return &Term{Kind: TApp, M: &Term{Kind: TApp, M: m.N, N: n}, N: r}, "ι", true
    }
    return nil, "", false
}
```

`Step` は、リデックスが存在する場合はルートでリデックスを収縮し、存在しない場合は $n$ の最初に $R_A\,a\,g\,n$ 内に進みます。 `ExampleNormalize_counts` は、各項のタイプ、値、ステップを示します。

```text
pred 3   : N = 2     3 β   1 ι
ack 2 2  : N = 7    47 β  31 ι
ack 3 1  : N = 13  176 β 117 ι
```

Lean では、リカーサー $R_A$ は、動機 `fun _ => A` を持つ `Nat.rec` であり、カーネルはそれを使用して計算します。

```lean
def predT (n : Nat) : Nat := Nat.rec (motive := fun _ => Nat) 0 (fun k _ => k) n
def ackT (m : Nat) : Nat → Nat :=
  Nat.rec (motive := fun _ => Nat → Nat) (fun n => n + 1)
    (fun _ f n => Nat.rec (motive := fun _ => Nat) (f 1) (fun _ r => f r) n) m
example : predT 3 = 2 := rfl
example : ackT 2 2 = 7 := rfl
```

## 正規化

Tait は、この微積分 [@tait1967] について第 2 章の方法を紹介しました。証明にはリカーサーに関する 1 つの新しい事実が必要ですが、@thm:stlc-tait の証明の残りの部分はそのままです。

::: theorem thm:indt-system-t-sn (Strong normalization of System T) {lean="none: the proof by reducibility for the recursor of System T is long"}
システム T のすべての型付き項は強力に正規化されています。
:::

::: proof
$\mathrm{Red}_{\mathbb{N}} = \mathrm{SN}$ および $\mathrm{Red}_{A \to B}$ を @def:stlc-reducible と同様に取り、それが抽象化ではない場合、用語を中立と呼びます ($0$ または $S\,n$)。 $R_A$ には常に 3 つの引数があるため、引数に適用される中立項は新しい redex を作成しません。そのため、CR1 から CR3 は @prop:stlc-reducible-sn の証明とともに保持されます。

項 $n \in \mathrm{SN}$ は、そのリダクションのツリーが無限のパスを持たずに有限に分岐しているため、ケーニッヒの補題によって有限の数のリダクションを持ちます。 $\ell(n)$ を、$n$ のリダクションの先頭にあるシンボル $S$ の最大数とする。 $n \to n'$の場合は$\ell(n') \le \ell(n)$、そして$\ell(m) < \ell(S\,m)$となります。

新しい事実は、$a \in \mathrm{Red}_A$、$g \in \mathrm{Red}_{\mathbb{N} \to A \to A}$、$n \in \mathrm{SN}$ は $R_A\,a\,g\,n \in \mathrm{Red}_A$ であるということです。第 2 章と同様に、$\nu(M)$ が $M$ の最長のリダクションの長さになるように、辞書編集順でペア $(\ell(n), \nu(a) + \nu(g) + \nu(n))$ に帰納法を使用します。この用語は中立であるため、CR3 までに各 1 ステップのリダクションが $\mathrm{Red}_A$ にあれば十分です。 $a$、$g$、または $n$ 内のステップにより、それらは CR2 によって削減可能に保たれ、$\ell(n)$ は増加せず、合計は減少します。 $n = 0$ の場合、ルートのステップは $a \in \mathrm{Red}_A$ になります。 $n = S\,m$の場合、$g\,m\,(R_A\,a\,g\,m)$になります。ここでは、$m \in \mathrm{SN}$ と $\ell(m) < \ell(n)$ なので、帰納法仮説による $R_A\,a\,g\,m \in \mathrm{Red}_A$、そして矢印の $\mathrm{Red}$ の定義による $g\,m\,(R_A\,a\,g\,m) \in \mathrm{Red}_A$ です。このケースでは、$\nu(m) = \nu(S\,m)$ 以降の最初のコンポーネントが必要です。

@thm:stlc-tait の証明では、型付き $M : A$ と約分可能な $\vec{N}$ に対して $M[\vec{x} := \vec{N}] \in \mathrm{Red}_A$ が示され、上記の事実と $n \in \mathrm{SN}$ に対して $0, S\,n \in \mathrm{SN}$ によって与えられる新しいケース $0$、$S\,n$、$R_A\,a\,g\,n$ が示されます。次に、CR1 と $\vec{N} = \vec{x}$ により定理が得られます。
:::

同じ引数が @exr:stlc-tait1967 として表示されます。証明では、集合 $\mathrm{Red}_A$ に関する公式の帰納法がタイプごとに 1 つずつ使用されますが、1 次算術の帰納法ですべてのタイプをカバーできるわけではありません。 System T が定義する関数は、このコストに一致します。

::: theorem thm:indt-system-t-pa (Gödel) {lean="none: the statement needs Peano arithmetic and provable totality, which are not defined in Lean"}
関数 $f : \mathbb{N}^k \to \mathbb{N}$ は、ペアノ算術で合計であることが証明されている場合に限り、$\mathbb{N} \to \cdots \to \mathbb{N} \to \mathbb{N}$ 型のシステム T の閉項によって定義されます。つまり、グラフを定義する $\Sigma_1$ 式 $\varphi(\vec{x}, y)$ があり、ペアノ算術で $\forall \vec{x}\,\exists y\,\varphi(\vec{x}, y)$ が証明されます。
:::

定理は [@godel1958; @girard1989] の証明なしで述べられています。 1 つの方向は、$\forall \vec{x}\,\exists y\,\varphi$ の証明を $y$ を計算する項に変えるゲーデルの弁証法解釈です。もう 1 つは、各項の正規化を個別に形式化します。独自のインデックスでタイプ $\mathbb{N} \to \mathbb{N}$ の各閉じた項を評価する関数は合計ですが、項によって、つまり @sec:stlc-expressive の対角引数によって定義されません。したがって、ペアノ算術はそれを完全に証明するものではありません。第 6 章では、システム F と 2 次算術について同じパターンが見つかりました。
