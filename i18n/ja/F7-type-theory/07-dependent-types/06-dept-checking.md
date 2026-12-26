---
title: 依存型による型チェック
---

依存型の場合、型は計算する項を保持できるため、チェッカーは構文によって型を比較できません。Leanが定義上の平等 (@def:typ-definitional-equality) と呼ぶものを決定する必要があります。

::: definition def:dept-conversion (変換)
定数と定義 $c := d$ の署名を修正しました。変換 $A \equiv B$ は、β ルール、ルール $\mathrm{fst}\,(a, b) \to a$ および $\mathrm{snd}\,(a, b) \to b$、注釈 (以下に定義) の消去 $(t : A) \to t$、および各定義のδ ルール $c \to d$ を含む項の最小合同です。これらのステップの帰納的および推移的クロージャとして $\twoheadrightarrow$ を記述します。 **変換ルール**は、
$$ \dfrac{\Gamma \vdash t : A \quad \Gamma \vdash B : s \quad A \equiv B}{\Gamma \vdash t : B}\ \mathrm{conversion} $$
:::

::: lean def:dept-conversion
:::

Σ型も定義もないので、$\equiv$はβ等価であり、これが@def:dept-ptsの変換規則となります。 @fig:dept-conversion はそれが必要な判断を示します。

::: figure fig:dept-conversion {fig=f7-dept-conversion width=1.0}
変換ルールが必要な判定。期待される型は β ステップによって正規化され、項の型が推測され、2 つの正規形はバインドされた変数の名前まで等しくなります。
:::

純粋な型システムは、$s : s'$ と $s : s''$ が $s' = s''$ を与え、ルール $(s_1, s_2, s_3)$ と $(s_1, s_2, s_3')$ が $s_3 = s_3'$ を与える場合に機能します。変換ルールの結論にはその前提と同じ用語があるため、チェッカーはそれをどこで使用するかを知っていなければならず、$A \equiv B$ を決定する必要があります。以下の定理は 2 番目の問題を解決し、双方向チェックにより 1 番目の問題を解決します。

::: theorem thm:dept-decidable (Deciding conversion) {lean="none: the proof needs the confluence of beta reduction on all terms and the normalization of typed terms, which are long"}
1. @def:dept-conversion のステップは合流し、$A$ と $B$ が共通の項になると、$A \equiv B$ が正確に成り立ちます。
2. $A$ と $B$ が強力に正規化されている場合、それらの正規形がバインドされた変数の名前まで等しい場合、$A \equiv B$ は正確に保持されます。したがって、変換は強力に正規化された条件に基づいて決定できます。
3. λ 立方体の各隅など、型付き項が強く正規化されている関数型純粋型システムでは、$\Gamma \vdash t : A$ という判断が決定可能です。
:::

::: proof
パート 1 では、ステップの 2 つの左側が重なっておらず、左側で変数を 2 回使用していません。したがって、第 1 章の並列リダクションの方法が引き継がれます (@lem:ulc-parallel、@thm:ulc-church-rosser)。並列リダクションは、β-redex のセット、ペアと定数の射影を一度に縮小し、その完全な展開には三角形のプロパティがあります。つまり、$\twoheadrightarrow$は合流します。 $A \equiv B$ が前進または後退の一連のステップによって行われる場合、合流点での長さの誘導により共通の縮小が得られます。逆は即時です。

パート 2 では、正規形式 $A'$ および $B'$ が存在し、これらは合流によって一意です (@prop:ulc-unique-normal-form)。 $A \equiv B$ の場合、パート 1 は共通のリダクション $C$ を示し、$C$ の正規形は $A$ および $B$ の正規形であるため、制限された名前までは $A' = B'$ になります。 $A \equiv A' = B' \equiv B$ 以降はその逆が当てはまります。どの戦略も正規形に達するため、テストは終了します。

パート 3 では、β 等価性の代わりに $\equiv$ を使用して @alg:dept-pts を実行します。各ステップは生成 (@lem:dept-pts-basic) のケースであるため、$t$ に $t$ がある場合、アルゴリズムは $t$ のタイプを返します。型付きの型付き用語のタイプのみを正規化するため、パート 2 で終了します。関数型システムでは、各用語には $\equiv$ [@barendregt1992] までの 1 つの型があるため、$A$ が並べ替えまたは型付きの用語であり、見つかった型が $A$ と変換できる場合、$\Gamma \vdash t : A$ は正確に保持されます。 λ-cube のコーナーは機能しており、@thm:dept-coc-sn によって強力に正規化されています。
:::

この章のチェッカーは $\lambda C$ で、ソートは $\mathrm{Type} : \mathrm{Kind}$、Σ タイプは $\mathrm{Type}$ です。 @thm:dept-decidable のパート 3 の証明は、その型指定された項が強く正規化されている場合にのみ引き継がれ、ここではそれを証明しません。

::: remark rem:dept-sn-hypothesis (強い正規化の仮説)
このセクションでは、$\mathrm{Type}$ 上のΣ型を持つ $\lambda C$ のすべての型付き項が強く正規化されているという仮説を立てます。 Σ型がなければ、これは @thm:dept-coc-sn [@coquand1988] です。 Luo は、拡張構文計算の強力な正規化を証明します。これは、述語的ソート [@luo1994] の上にある述語的宇宙の塔の $\lambda C$ に Σ 型を追加します。私たちの Σ タイプは、予測不可能な並べ替え $\mathrm{Type}$ 自体に依存していますが、これは彼の定理ではカバーされていません。したがって、型チェックの決定可能性と以下のチェッカーの終了はこの仮説に基づいています。
:::

## 確認と推論

@thm:dept-decidable のパート 3 には、各 λ のドメインが必要です。 **双方向型チェック** には 2 つの判断があります。推論では $\Gamma \vdash t \Rightarrow A$、型は項から出てきます。チェックでは、$\Gamma \vdash t \Leftarrow A$、型は与えられます。 λ とペアがチェックされるため、ドメインは必要ありません。検査可能な用語 $c$ と推論可能な用語 $e$ は次のとおりです。
$$ c ::= \lambda x.\,c \mid (c, c) \mid e, \qquad e ::= x \mid e\,c \mid \mathrm{fst}\,e \mid \mathrm{snd}\,e \mid (c : e) \mid \mathrm{Type} \mid \Pi x{:}e.\,e \mid \Sigma x{:}e.\,e. $$
$(c : A)$ という用語は注釈です。ルールは次のとおりです
$$ \begin{gathered} \dfrac{x : A \in \Gamma}{\Gamma \vdash x \Rightarrow A} \qquad \dfrac{\Gamma \vdash A \Rightarrow s \quad \Gamma \vdash c \Leftarrow A}{\Gamma \vdash (c : A) \Rightarrow A} \\[8pt] \dfrac{\Gamma \vdash e \Rightarrow \Pi x{:}A.B \quad \Gamma \vdash c \Leftarrow A}{\Gamma \vdash e\,c \Rightarrow B[x := c]} \qquad \dfrac{\Gamma \vdash e \Rightarrow \Sigma x{:}A.B}{\Gamma \vdash \mathrm{snd}\,e \Rightarrow B[x := \mathrm{fst}\,e]} \end{gathered} $$ {#eq:dept-infer}
推論には、前回のような $\mathrm{fst}$ のルールと、$\mathrm{Type}$ と Π のルール (@def:dept-pts の場合)、および Σ のルール (@def:dept-sigma の場合) を使用します。
$$ \dfrac{\Gamma, x : A \vdash c \Leftarrow B}{\Gamma \vdash \lambda x.\,c \Leftarrow \Pi x{:}A.B} \qquad \dfrac{\Gamma \vdash c_1 \Leftarrow A \quad \Gamma \vdash c_2 \Leftarrow B[x := c_1]}{\Gamma \vdash (c_1, c_2) \Leftarrow \Sigma x{:}A.B} \qquad \dfrac{\Gamma \vdash e \Rightarrow A' \quad A' \equiv A}{\Gamma \vdash e \Leftarrow A} $$ {#eq:dept-check}
チェック用に。型は正規形で保持されるため、前提条件 $e \Rightarrow \Pi x{:}A.B$ は、$e$ で見つかった型が Π 型に正規化されることを意味します。 @fig:dept-modes がルールを描きます。

::: figure fig:dept-modes {fig=f7-dept-modes width=1.0}
双方向ルール。最後のルールはモードを変更します。これは型を推論し、指定された型と比較し、変換ルールの唯一の使用法です。
:::

$A$ に対してチェックされる $c$ の場合、各 λ がチェックされる Π 型のドメインを取得する項に対して $c^A$ と書き、各注釈 $(c : A)$ は $c$ になります。

::: theorem thm:dept-bidirectional (Bidirectional checking is sound and complete) {lean="none: this library has only soundness, not completeness"}
1. 健全性: $\Gamma \vdash e \Rightarrow A$ の場合は $\Gamma \vdash e^* : A$、タイプが $\Gamma \vdash c \Leftarrow A$ で $A$ の場合は $\Gamma \vdash c^A : A$。ここで、$e^*$ は、導出によってドメインが埋められた $e$ であり、型のチェック可能な用語 $c$ は $c^A$ を表します。
2. 完全性: $t$ を $\Gamma \vdash t : A$ の正規形の項とし、$t^\circ$ を λ のドメインを除いた $t$ とする。次に、$A' \equiv A$ ごとに $\Gamma \vdash t^\circ \Leftarrow A'$ になります。
:::

::: proof
パート 1 は帰納法による導出です。変数は開始と弱化を使用します。 λ について、帰納法仮説は $\Gamma, x : A \vdash c^B : B$ を与え、抽象化は $\Gamma \vdash \lambda x{:}A.\,c^B : \Pi x{:}A.B$ を与えます。アプリケーションの場合、変換により $e^*$ の型が $\Pi x{:}A.B$ に変わり、アプリケーション ルールにより $\Gamma \vdash e^*\,c^A : B[x := c^A]$ が与えられます。注釈は即座に表示されます。モードの変更が変換規則です。ペアの場合、帰納仮説と $\Sigma\mathrm{I}$ により、タイプ $\Sigma x{:}A.B$ が得られます。プロジェクションはアプリケーションのようなものです。

パート 2 の場合、通常の項は、λ、ペア、ソート、Π タイプ、Σ タイプ、または中立項です。中立項は、$h$ が変数、各 $u_i$ が引数または投影である $h\,u_1 \cdots u_n$ です。 $t$ の帰納法により、$\Gamma \vdash t : A$ を持つ中立 $t$ が $A'' \equiv A$ 型を推測することも証明します。変数の場合、生成では $B \equiv A$ で $x : B \in \Gamma$ が与えられ、変数のルールでは $B$ が推論されます。中立の $f\,u$ の場合、帰納法仮説により $f$ のタイプ $C$ が推測され、生成により $\Gamma \vdash u : D$ および $A \equiv E[x := u]$ を含む $C \equiv \Pi x{:}D.E$ が得られます。 $C$ と $\Pi x{:}D.E$ の一般的な還元 (@thm:dept-decidable) は Π 型であるため、$C$ はある $\Pi x{:}D'.E'$ に正規化され、単射により $D' \equiv D$ と $E' \equiv E$ が得られます。帰納法仮説は $u^\circ \Leftarrow D'$ をチェックするため、適用規則は $A$ と変換可能な $E'[x := u]$ を推測します。 $t = \lambda x{:}B.b$ の場合、生成により $\Gamma, x : B \vdash b : E$ を含む $A' \equiv A \equiv \Pi x{:}B.E$ が得られるため、前と同様、$A'$ の通常形式は $B' \equiv B$ および $E' \equiv E$ を含む $\Pi x{:}B'.E'$ になります。コンテキスト内の変換は $\Gamma, x : B' \vdash b : E$ を与え、帰納法仮説はそこに $b^\circ \Leftarrow E'$ を与え、λ の法則が適用されます。中立項は、$A'' \equiv A \equiv A'$ を使用してタイプ $A''$ を推測し、モードの変更が適用されます。生成と単射は同じ証明を持つ Σ 型に当てはまります。したがって、ペアは λ のようなものであり、射影はアプリケーションのようなものです。ソート、Π型、Σ型は中立用語のようなものです。
:::

正規ではない項には注釈が必要です。$(\lambda x.\,x)\,\mathrm{zero}$ では先頭の λ のみを確認できますが、$(\lambda x.\,x : \mathrm{Nat} \to \mathrm{Nat})\,\mathrm{zero}$ は $\mathrm{Nat}$ を推論します。

::: algorithm alg:dept-check (Bidirectional checking for Π and Σ) {lean="none: the terms in Lean have no Sigma types, no pairs and no signature"}
入力: シグネチャ、コンテキスト、およびタイプ $A$ または $e$ の $c$。出力: 成功、または $e$ のタイプ、モードのログ、または失敗した最初のルール。

1. $c \Leftarrow A$ を確認するには: $c$ が λ で $A$ が Π タイプ、または $c$ がペアで $A$ が Σ タイプの場合、@eq:dept-check のルールを使用します。それ以外の場合は、$c \Rightarrow A'$ を推論し、$A' \equiv A$ をテストします。
2. $e \Rightarrow {?}$ を推論するには、$e$ の外側の形式に @eq:dept-infer のルールを使用し、$e$ が λ またはペアの場合は失敗します。
3. $A' \equiv A$ をテストするには: @alg:dept-nbe を使用して両方の正規形を計算し、それらをバインドされた変数の名前と比較します。
:::

`check.go` のチェック モードは、型を @alg:dept-nbe の値として保持します。 `conv` は 2 つの値を読み取り、それらを `Alpha` と比較します。

```go file=examples/F7/dept/check.go region=dept-check
// Check is the mode ⇐: it tests t against the type a. A λ goes under a Π
// and a pair goes into a Σ; any other term changes mode, and its inferred
// type must be convertible with a.
func (k *Checker) Check(t Term, a Value) error {
    k.Log = append(k.Log, fmt.Sprintf("%scheck %s ⇐ %s", strings.Repeat("  ", k.depth), Show(t), k.show(a)))
    k.depth++
    defer func() { k.depth-- }()
    switch t := t.(type) {
    case *Lam:
        pi, ok := a.(*VPi)
        if ok && t.A == nil {
            x, done := k.bind(t.X, pi.A)
            defer done()
            return k.Check(t.Body, pi.B(x))
        }
    case *Pair:
        if sg, ok := a.(*VSigma); ok {
            if err := k.Check(t.L, sg.A); err != nil {
                return err
            }
            return k.Check(t.R, sg.B(k.eval(t.L)))
        }
    }
    b, err := k.Infer(t)
    if err != nil {
        return err
    }
    return k.conv(b, a)
}

```

2 番目の部分の長さが間違っているペアは、モードの変更に失敗します。

```text
check (zero, nil) ⇐ Σ(n : Nat). Vec (succ n)
  check zero ⇐ Nat
    infer zero ⇒ Nat
    conv Nat ≡ Nat
  check nil ⇐ Vec (succ zero)
    infer nil ⇒ Vec zero
    conv Vec zero ≢ Vec (succ zero)
dept: Vec zero and Vec (succ zero) are not convertible
```

## 評価による正規化

**評価による正規化** は、用語にホスト言語での意味を与え、通常の用語として読み戻します。 λ は Go クロージャになるため、ホスト言語は各 β ステップを実行します。値は、クロージャ、ペア、ソート、Π型またはΣ型、または先頭に変数を持つ中立値です。

::: algorithm alg:dept-nbe (Normalization by evaluation) {lean="none: the evaluation into closures needs a domain of values, which is not yet defined in Lean"}
入力: 項 $t$ と各自由変数の値。出力: $t$ の正規形。

1. 評価する。変数はその値を取得し、定義された定数はその定義の値を取得します。 λ は、引数を追加して本体を評価するクロージャになります。 $f\,a$ の場合、$a$ の値で $f$ のクロージャを呼び出すか、$f$ がクロージャを与えない場合はニュートラル アプリケーションを構築します。投影は似ており、注釈 $(c : A)$ は $c$ として評価されます。
2. 読み返してください。クロージャーの場合、新しいニュートラル変数 $y$ で呼び出し、結果 $N$ を読み戻し、$\lambda y.\,N$ を返します。 Π型とΣ型は似ています。他の値は部分ごとに読み戻されます。
:::

主な評価事例としては、

```go file=examples/F7/dept/nbe.go region=dept-eval
case *Lam:
    var a Value
    if t.A != nil {
        a = Eval(env, t.A)
    }
    return &VLam{t.X, a, func(v Value) Value { return Eval(env.Extend(t.X, v), t.Body) }}
case *App:
    return Apply(Eval(env, t.F), Eval(env, t.Arg))
```

ここで、`Apply` は `VLam` のクロージャを呼び出し、他の値に基づいて `NApp` を構築します。リードバック `Quote` は、使用中の名前のセット `used` を保持し、クロージャとアプリケーションのケースは次のとおりです。

```go file=examples/F7/dept/nbe.go region=dept-quote
under := func(x string, f func(Value) Value) (string, Term) {
    y := Fresh(used, x)
    used[y] = true
    defer delete(used, y)
    return y, Quote(used, f(&NVar{y}))
}
switch v := v.(type) {
case *VLam:
    var a Term
    if v.A != nil {
        a = Quote(used, v.A)
    }
    y, b := under(v.X, v.F)
    return &Lam{y, a, b}
case *NApp:
    return &App{Quote(used, v.F), Quote(used, v.Arg)}
```

`Normalize` は評価してから読み取ります。 @fig:dept-nbe は、これら 4 つの用語の最初の用語に続きます。 3 番目は、キャプチャを回避する名前変更を示しています。

```text
(λf x. f (f x)) (λy. succ y)  ⇝  λx. succ (succ x)
λp. (snd p, fst p)  ⇝  λp. (snd p, fst p)
(λx y. x) y  ⇝  λy'. y
fst ((λz. z), w) a  ⇝  a
```

::: figure fig:dept-nbe {fig=f7-dept-nbe width=1.0}
$(\lambda f\,x.\,f\,(f\,x))\,(\lambda y.\,\mathrm{succ}\,y)$の評価による正規化。評価により終了となります。リードバックでは、新しい変数 $x$ でそれが呼び出され、ニュートラル値 $\mathrm{succ}\,(\mathrm{succ}\,x)$ が得られ、それが $\lambda x$ の下にリードバックされます。
:::

::: proposition prop:dept-nbe (Normalization by evaluation is correct) {lean="none: the proof needs a model of normalization by evaluation, which is long"}
$t$ を強力に正規化する用語としましょう。次に、$t$ 上の @alg:dept-nbe は、各自由変数が中立値としてそれ自体に送信され、終了し、バインドされた変数の名前までの $t$ の通常形式を返します。
:::

::: proof
各値 $v$ を項 $\lceil v \rceil$ として読みます。 $x$ によって拡張された $\rho$ の $b$ を評価するクロージャは $(\lambda x.\,b)[\rho]$ です。ここで、$[\rho]$ は空き $y$ ごとに $\rho(y)$ の項を置き、その他の値は部分的に読み取られます。まず、$\rho$ での $u$ の評価が $v$ になる場合は、$u[\rho] \twoheadrightarrow \lceil v \rceil$ になります。証明は評価に対する帰納法によって行われ、その主なケースは $u = f\,a$ です。ここで、$f$ は $\sigma$ で $\lambda x.\,b$ のクロージャを与え、$a$ は $w$ を与え、呼び出しは $v$ を与えます。次に、$u[\rho] \twoheadrightarrow ((\lambda x.\,b)[\sigma])\,\lceil w \rceil$、1 つの β ステップにより $b[\sigma, x := \lceil w \rceil]$ が得られ、帰納法仮説により $\twoheadrightarrow \lceil v \rceil$ が得られます。 $u = (c : A)$ の場合、1 つの消去ステップで $c[\rho]$ が得られます。次に、$v$ のリードバック $N$ には $\lceil v \rceil \twoheadrightarrow N$ があります。クロージャの場合、これは $(\lambda x.\,b)[\rho] = \lambda y.\,b[\rho, x := y]$ からバインドされた名前までの $\lambda y$ に基づく最初のクレームです。また、ニュートラル値の先頭に変数があるため、$N$ は正常です。したがって、$t \twoheadrightarrow N$ と $N$ は通常形であり、$N$ は合流による $t$ の通常形です。終了の場合、クロージャの呼び出し、ペアの射影、消去された注釈、および 1 つの実行の展開された定数は、有限である $t$ からのリダクション シーケンスを形成します。これらの 2 つのステップの間で、実行は制限された数の他のステップを実行します。
:::

強力な正規化が必要です。評価では各引数が最初に計算されるため、$(\lambda x.\,y)\,\Omega$ では停止しません (@prop:ulc-omega)。チェッカーは、@rem:dept-sn-hypothesis によって強力に正規化されている型指定された項のみを正規化するため、`conv` は @thm:dept-decidable のパート 2 によって変換を決定します。

::: check chk:dept-checking
1. 変換ルールが構文指示されていないのはなぜですか?
2. $\lambda x.\,x$、$x\,y$、$(\lambda x.\,x : A \to A)$ のどれが推測できますか?
3. $x$ という名前が使用されている場合、$\lambda x.\,x$ の値をリードバックすると何が返されますか?
:::
