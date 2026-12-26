---
title: 「λキューブ」
---

$\Pi n{:}\mathrm{Nat}.\,\mathrm{Vec}\,n$ では、型は用語に依存します。 $\forall X.X \to X$ では、項は引数として型を受け取ります。そして、$\lambda X.X \to X$ は型演算子、つまり型から型への関数です。これら 3 つの依存方向は、Π 型を形成する 3 つの方法です。それらを 1 つのルール セットで記述すると、型と用語は 1 つの構文を共有し、並べ替えによって型が分類されます。$*$ は型の種類で、$\square$ は $*$ の種類です。

::: definition def:dept-pts (純粋な型システム)
**純粋な型システム**は、種類の集合 $\mathcal{S}$、公理 $s_1 : s_2$ と $s_1, s_2 \in \mathcal{S}$ の集合 $\mathcal{A}$、および規則 $(s_1, s_2, s_3)$ と $s_1, s_2, s_3 \in \mathcal{S}$ の集合 $\mathcal{R}$ によって与えられます。その条件は
$$ t ::= x \mid s \mid \Pi x{:}t.t \mid \lambda x{:}t.t \mid t\,t $$
β ルール $(\lambda x{:}A.b)\,a \to_\beta b[x := a]$ と @def:ulc-beta-eta の β 等価性 $=_\beta$ を使用します。その入力規則は次のとおりです。
$$ \dfrac{}{\vdash s_1 : s_2}\ \mathrm{axiom}\ (s_1 : s_2 \in \mathcal{A}) \qquad \dfrac{\Gamma \vdash A : s}{\Gamma, x : A \vdash x : A}\ \mathrm{start} \qquad \dfrac{\Gamma \vdash t : C \quad \Gamma \vdash A : s}{\Gamma, x : A \vdash t : C}\ \mathrm{weakening} $$
$$ \begin{gathered} \dfrac{\Gamma \vdash A : s_1 \quad \Gamma, x : A \vdash B : s_2}{\Gamma \vdash \Pi x{:}A.B : s_3}\ \mathrm{product}\ ((s_1, s_2, s_3) \in \mathcal{R}) \\[8pt] \dfrac{\Gamma, x : A \vdash b : B \quad \Gamma \vdash \Pi x{:}A.B : s}{\Gamma \vdash \lambda x{:}A.b : \Pi x{:}A.B}\ \mathrm{abstraction} \end{gathered} $$
$$ \dfrac{\Gamma \vdash f : \Pi x{:}A.B \quad \Gamma \vdash a : A}{\Gamma \vdash f\,a : B[x := a]}\ \mathrm{application} \qquad \dfrac{\Gamma \vdash t : A \quad \Gamma \vdash B : s \quad A =_\beta B}{\Gamma \vdash t : B}\ \mathrm{conversion} $$
ここで、$s, s_1, s_2, s_3 \in \mathcal{S}$、および開始および弱化では、変数 $x$ は $\Gamma$ で宣言されていません。ルール $(s_1, s_2)$ は $(s_1, s_2, s_2)$ を表します。
:::

::: lean def:dept-pts
:::

変換ルールは@sec:dept-piが当たり前と思っていたルールです。 **λ-cube** は、$\mathcal{S} = \{*, \square\}$、公理 $* : \square$、規則 $(*, *)$、および $(\square, *)$、$(*, \square)$、および $(\square, \square)$ のサブセットを含む 8 つの純粋な型システムのファミリーです。ルール $(*, *)$ は単純型微積分のタイプ $A \to B$ を形成し、$(\square, *)$ はシステム F のタイプ $\Pi X{:}*.A$ を形成します。ルール $(*, \square)$ は、$\mathrm{Vec}$ などのファミリーの種類 $\mathrm{Nat} \to *$ を形成し、$(\square, \square)$ はタイプ演算子の種類 $* \to *$ を形成します。 @fig:dept-cubeは8隅を描きます。

::: figure fig:dept-cube {fig=f7-dept-cube width=1.0}
正面左下に$\lambda{\to}$があるλ-cube。各矢印は 1 つのルール (上 $(\square, *)$、右 $(*, \square)$、後 $(\square, \square)$) を追加します。システム F は $\lambda 2$、システム F$\omega$ (型演算子を持つシステム F) は $\lambda\omega$、@sec:dept-pi の Π 型は $\lambda P$ を与え、$\lambda C$ には 4 つのルールがすべてあります。
:::

@fig:dept-pts は 3 つのシステムをデータとして提供します。 Lean は純粋な型システムではありませんが、そのソートと Π 型はパターンに従います。

::: figure fig:dept-pts {fig=f7-dept-pts width=1.0}
$\mathcal{S}$、公理 $\mathcal{A}$、ルール $\mathcal{R}$ のテーブルとしての 3 つの純粋な型システム。単純型計算と $\lambda C$ はルールのみが異なります。Leanでは、ソートは $\mathrm{Prop}$ の上に塔を形成し、ルール $(s, \mathrm{Prop}, \mathrm{Prop})$ は各 Π タイプを $\mathrm{Prop}$ の命題に保持します。
:::

::: lemma lem:dept-pts-basic (Properties of every pure type system) {lean="none: this library has only generation for a Π-type, not for the other forms of a term, and not Π-injectivity"}
すべての純粋な型システムでは、次のことが当てはまります。

1. 置換: $\Gamma, x : A, \Delta \vdash t : C$ および $\Gamma \vdash a : A$ の場合は、$\Gamma, \Delta[x := a] \vdash t[x := a] : C[x := a]$。
2. 生成: $\Gamma \vdash t : C$ の場合、$t$ の外形の公理、開始、積、抽象化、または適用規則の前提が、いくつかの種類と型に当てはまります。型 $C$ は、そのルールの結論の型と β に等しいです。
3. タイプは型付けされます。$\Gamma \vdash t : C$ の場合、$C$ はソート、または $s$ のソートの場合は $\Gamma \vdash C : s$ です。
4. Π-単射: $\Pi x{:}A.B =_\beta \Pi x{:}A'.B'$ の場合、$A =_\beta A'$ および $B =_\beta B'$。
:::

::: proof
パート 1 では、導出について帰納します。各ルールは置換後に同じルールにマップされ、$x$ 自体の開始ルールは、$\Delta[x := a]$ によって弱められた $\Gamma \vdash a : A$ の派生によって置き換えられます。

パート 2 では、$\Gamma \vdash t : C$ の導出は、$t$ の外側の形式のルールと、その後の弱化と変換のステップで終了します。弱体化は敷地内に移動し、変換により $C$ β が等しく保たれます。

パート 3 では、導出について帰納します。応用の場合、$C = B[x := a]$の場合、帰納仮説は$\Gamma \vdash \Pi x{:}A.B : s$、生成は$\Gamma, x : A \vdash B : s_2$、代入は$\Gamma \vdash B[x := a] : s_2$となります。

パート 4 では、$\Pi$ がもう 1 つのバインダーであるため、チャーチ・ロッサーの定理 (@thm:ulc-church-rosser) は同じ証明で成り立ちます。 $\Pi x{:}A.B$ の削減は $A$ および $B$ 内に留まるため、共通の削減は $\Pi x{:}A_2.B_2$ と $A \twoheadrightarrow_\beta A_2$、$A' \twoheadrightarrow_\beta A_2$、$B \twoheadrightarrow_\beta B_2$、および $B' \twoheadrightarrow_\beta B_2$ になります。
:::

::: theorem thm:dept-subject-reduction (Subject reduction) {lean="none: the proof needs the injectivity of Pi types, which needs the confluence of beta reduction, and the proof is long"}
すべての純粋な型システムで、$\Gamma \vdash t : C$ と $t \to_\beta t'$ の場合は、$\Gamma \vdash t' : C$。
:::

::: proof
導出に関する帰納法により、コンテキスト内のステップ $\Gamma \to_\beta \Gamma'$ が $\Gamma' \vdash t : C$ を与えることも証明します。リデックスが前提内または $\Gamma$ 内にある場合、帰納仮説と同じルールが適用され、変更された場合は変換ステップによって結論のタイプが戻されます。

残りのケースは、$t = (\lambda x{:}A.b)\,a$ が redex であり、$t' = b[x := a]$ である場合のアプリケーション ルールです。敷地は$\lambda x{:}A.b : \Pi x{:}A'.B'$と$a : A'$で、$C = B'[x := a]$があります。生成すると、$\Gamma, x : A \vdash b : B$ および $\Gamma \vdash \Pi x{:}A.B : s$ と $\Pi x{:}A.B =_\beta \Pi x{:}A'.B'$ が与えられます。 Π単射により、$A =_\beta A'$ および $B =_\beta B'$。生成では $\Gamma \vdash A : s_1$ が得られるため、変換では $\Gamma \vdash a : A$ が得られ、置換では $\Gamma \vdash b[x := a] : B[x := a]$ が得られます。 $\Pi x{:}A'.B'$ のパート 3、2、1 は $\Gamma \vdash C : s_2$、$B[x := a] =_\beta C$ となるため、変換すると $\Gamma \vdash b[x := a] : C$ になります。
:::

::: theorem thm:dept-cube (The λ-cube) {lean="none: this library has only the types of the three terms in the systems with the rule, not the claim that the eight systems differ"}
1. キューブの 2 つのシステムにルール セット $\mathcal{R} \subseteq \mathcal{R}'$ がある場合、$\mathcal{R}$ で導出可能な各判断は、$\mathcal{R}'$ で導出できます。したがって、@fig:dept-cube の各矢印は包含物です。
2. $A : *$ のコンテキストでは、$\lambda B{:}*.\,\lambda x{:}B.x$ という用語は $(\square, *)$ を持つシステムに正確にタイプを持ち、$\lambda x{:}A.A$ という用語は $(*, \square)$ を持つシステムに正確に、そして $\lambda B{:}*.\,B \to B$ という用語は $(\square, \square)$ を持つシステムに正確にタイプを持ちます。したがって、8 つのシステムは 8 つの異なる用語セットを入力します。
:::

::: proof
$\mathcal{R}$ による導出では $\mathcal{R}'$ のルールのみが使用されるため、パート 1 が成立します。パート 2 では、最初の項を扱います。他の2つは似ています。 $(\square, *)$ の場合、$(*, *)$ は $A : *, B : *$ というコンテキストで $B \to B : *$ を与えるため、この用語のタイプは $\Pi B{:}*.\,B \to B$ になります。

逆に$A : * \vdash \lambda B{:}*.\,\lambda x{:}B.x : C$とします。生成により、$A : * \vdash \Pi B{:}*.D : s$ を使用した $\Gamma = A : *, B : *$ の $\lambda x{:}B.x$ のタイプ $D$ が与えられ、次に $A : * \vdash * : s_1$、$\Gamma \vdash D : s_2$、ルール $(s_1, s_2, s_3)$ が与えられます。 $*$ を生成すると $s_1 =_\beta \square$ が得られるため、別個の正規項としての $s_1 = \square$ は β 等価ではありません。内部 λ の生成により $D =_\beta B \to B$ が得られ、チャーチ ロッサーと主語削減により $\Gamma \vdash B \to B : s_2$ が得られます。 $B \to B$ の両方の部分のソートは $*$ で、$(*, *)$ で始まるキューブの唯一のルールは $(*, *, *)$ であるため、$s_2 = *$ になります。したがって、ルール $(\square, *)$ がシステム内にあります。
:::

::: algorithm alg:dept-pts (純粋な型システムの型推論)
入力: システムの種類、公理、規則、コンテキスト、および用語 $t$。出力: $t$ のタイプ、または失敗した最初のルール。

1. $t$ が $s$ ソートの場合は、$s : s' \in \mathcal{A}$ で $s'$ を返すか、「公理なし」で失敗します。
2. $t$ が変数の場合は、コンテキストでその型を返します。
3. $t = \Pi x{:}A.B$ の場合、$A$ のソート $s_1$ と、$x : A$ を追加して $B$ のソート $s_2$ をそれぞれ正規化まで推論します。 $(s_1, s_2, s_3) \in \mathcal{R}$ の場合は $s_3$ を返すか、「ルールなし」で失敗します。
4. $t = \lambda x{:}A.b$ の場合、$x : A$ を追加し、$b$ の型 $B$ を推測し、ステップ 3 で $\Pi x{:}A.B$ にソートがあることを確認し、$\Pi x{:}A.B$ を返します。
5. $t = f\,a$ の場合、$f$ の型を $\Pi x{:}A.B$ に正規化し、$a$ の型 $A'$ を推測し、$A$ と $A'$ の正規形を比較して、$B[x := a]$ を返します。
:::

::: lean alg:dept-pts
:::

生成に続いて手順が実行され、正規化には @sec:dept-checking の方法が使用されます。 `pts.go` のステップ 3 は次のようになります。

```go file=examples/F7/dept/pts.go region=dept-pts
case *Pi:
    s1, err := r.sortOf(env, t.A)
    if err != nil {
        return nil, err
    }
    env2, done := r.bind(env, t.X, Eval(env, t.A))
    defer done()
    s2, err := r.sortOf(env2, t.B)
    if err != nil {
        return nil, err
    }
    if s3, ok := r.spec.Rules[[2]string{s1, s2}]; ok {
        return &VSort{s3}, nil
    }
    return nil, fmt.Errorf("no rule (%s, %s)", s1, s2)
```

コマンド `dept -cube` は、@thm:dept-cube の 3 つのテスト項と、$(*, *)$ のプレーン ID $\lambda x{:}A.x$ を 8 つのコーナーで実行します。ここで、`λω_` は $\lambda\underline{\omega}$ を表します。

```text
rule  (*,*) (□,*) (*,□) (□,□)
λ→    yes   no    no    no
λ2    yes   yes   no    no
λω_   yes   no    no    yes
λω    yes   yes   no    yes
λP    yes   no    yes   no
λP2   yes   yes   yes   no
λPω_  yes   no    yes   yes
λC    yes   yes   yes   yes
```

$\lambda{\to}$ では、多態性アイデンティティは `no rule (□, *)` のステップ 3 で失敗します。

::: proposition prop:dept-system-f (System F is λ2) {lean="none: the translation needs one sequence of indices for the type variables and the term variables of System F, and the proof is long"}
システム F (@def:sysf-typing) の種類と用語を $\forall X.A \mapsto \Pi X{:}*.A$、$A \to B \mapsto \Pi y{:}A.B$ と $y$ new、$\Lambda X.M \mapsto \lambda X{:}*.M$、$M\,[A] \mapsto M\,A$ で翻訳し、$M$ の翻訳には $M'$ と書きます。システム F の $\Gamma \vdash M : A$ の場合、各コンテキスト $\Gamma'$ をリストする $\Theta$ の $\lambda 2$ の $\Theta \vdash M' : A'$ と、それぞれ最初の使用前に $\Gamma$、$M$、または $A$ で解放される各型変数の宣言 $X : *$。
:::

::: proof
まず、$A$ の自由型変数が $\Theta$ で宣言されている場合、$A$ の帰納法により $\Theta \vdash A' : *$ が宣言されます。開始と弱化による変数、$(*, *)$ による矢印、および $(\square, *)$ による $\forall X.A$ です。

次に、そのようなすべての $\Theta$ について導出を行います。ルール var、${\to}\mathrm{I}$ および ${\to}\mathrm{E}$ は、弱化、抽象化、および適用から始まるようにマップされます。 ${\forall}\mathrm{I}$ の場合は、$\Gamma \vdash M : A$ を $X \notin \operatorname{FTV}(\Gamma)$ にします。この場合、$\Gamma'$ のタイプは $X$ を使用しないため、$\Theta, X : *$ は必要な形式のコンテキストになります。帰納法仮説は $\Theta, X : * \vdash M' : A'$ を与え、抽象化は $\Theta \vdash \lambda X{:}*.M' : \Pi X{:}*.A'$ を与えます。 ${\forall}\mathrm{E}$ の場合、最初のクレームは $\Theta \vdash B' : *$ を与え、適用ルールは $\Theta \vdash M'\,B' : A'[X := B']$ を与え、$A'[X := B']$ は $A[X := B]$ の変換です。
:::

逆もまた [@barendregt1992] になります。

::: check chk:dept-cube
1. タイプ $\mathrm{Nat} \to *$ にはどのルールが必要で、どのコーナーにそれが必要ですか?
2. $A : *$ というコンテキストでは、$\lambda F{:}* \to *.\,F\,A$ はどのコーナーにタイプを持っていますか?
3. 公理 $* : \square$ が $\square$ に型を与えないのはなぜですか?
:::
