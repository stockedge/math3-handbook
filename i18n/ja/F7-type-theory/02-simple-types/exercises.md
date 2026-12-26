---
title: 演習
---

::: exercise exr:stlc-first-types {level=1}
@def:stlc-typing のルールでそれぞれの判断を導き出すか、失敗するルールを見つけます。

1. $\vdash \lambda x{:}o \to o.\lambda y{:}o.x y : (o \to o) \to o \to o$
2. $\vdash \lambda x{:}o.\lambda f{:}o \to o \to o.f x x : o \to (o \to o \to o) \to o$
3. $\vdash \lambda g{:}(o \to o) \to o.g(\lambda z{:}o.z) : ((o \to o) \to o) \to o$
4. $\vdash \lambda x{:}o \to o.x x : (o \to o) \to o$
:::

::: exercise exr:stlc-typable {level=1}
これらの純粋な用語のうちどれがカリー形式のタイプを持つかを判断してください。型を持つそれぞれの主な型を @alg:stlc-infer で指定し、他のものに型がない理由を述べます。

1. $\lambda x.\lambda y.y x$
2. $\lambda x.x(\lambda y.y)$
3. $\lambda x.\lambda y.x y y$
4. $(\lambda x.\lambda y.y)(\lambda z.z z)$
5. $\lambda f.\lambda x.x$
:::

::: exercise exr:stlc-twice {level=1}
$\mathit{twice} = \lambda f.\lambda x.f(f x)$、入力されていない数字 $\overline{2}$ とします。

1. $\overline{0} = \lambda f.\lambda x.x$、$\overline{1} = \lambda f.\lambda x.f x$、$\overline{2}$、$\overline{3}$ の主要なタイプを見つけます。 $\overline{1}$ のプリンシパル タイプが $\overline{2}$ のプリンシパル タイプよりも一般的なのはなぜですか?
2. $\mathit{twice}\,\mathit{twice}$ がカリー形式の型を持つことを示し、主な型の派生形で $\mathit{twice}$ の 2 つのコピーの型を与えます。
:::

::: exercise exr:stlc-church-s {level=2}
教会スタイルのバージョン $S = \lambda x.\lambda y.\lambda z.x z(y z)$ の $S_{A,B,C}$ と $K = \lambda x.\lambda y.x$ の $K_{A,B}$ をバインド変数の型 $A$、$B$、および $C$ として指定し、それらの型を指定します。次に、教会スタイルの用語が $A \to A$ 型になるように、$S K K$ の 3 つの部分の型を選択します。パッケージのコマンド `stlc` を使用して、$A = o$ の答えを確認してください。
:::

::: exercise exr:stlc-expansion {level=2}
1. $(\lambda x.\lambda y.y)(\lambda z.z z) \to_\beta \lambda y.y$ を示します。ここで、reduct には型があり、項には型がありません。
2. $(\lambda i.i\,i)(\lambda x.x) \to_\beta (\lambda x.x)(\lambda x.x)$ についても同じことを行います。ここでは redex の変数が本体内にあります。
3. Church のスタイルでは、$x \notin \operatorname{dom}(\Gamma)$ と $P$ のバインドされていない変数を持つ $\Gamma \vdash Q : A$ を $Q$ で解放します。 $\Gamma \vdash P[x := Q] : B$ の場合は $\Gamma, x : A \vdash P : B$、したがって $\Gamma \vdash (\lambda x{:}A.P) Q : B$ となることを証明します。 $P = x$ の場合は、@sec:stlc-properties のどの命題を使用しますか?
:::

::: exercise exr:stlc-skk {level=2}
$M = S K K$ を、@exr:stlc-church-s のように $S$ および $K$ とともに純粋な用語として書き出すとします。 $\tau(M)$ 型と $E(M)$ の 5 つの方程式を記述し、@sec:stlc-inference の $S$ の例のように型変数に番号を付けて、@alg:stlc-infer で解きます。 `go run ./F7/stlc/cmd/stlc -infer` を使用して手順を確認すると、手順が印刷されます。
:::

::: exercise exr:stlc-weak-trace {level=2}
用語に対して @alg:stlc-normalize を手動で実行します
$$ (\lambda x{:}o \to o.\lambda y{:}o.x(x y))((\lambda z{:}o \to o.z)(\lambda w{:}o.w)). $$
各 redex の次数、各ステップの $(d, n)$ のペア、および正規形を与えます。ルートの redex が最初に契約された場合、ペアはどうなりますか?
:::

::: exercise exr:stlc-closed-normal {level=2}
@lem:stlc-closed-normal の証明の方法を使用して、各タイプの閉じられた通常の教会スタイルの用語をリストします。

1. $o \to o \to o$
2. $(o \to o) \to o$
3. $o \to (o \to o) \to o$
:::

::: exercise exr:stlc-infer-combinators {level=2 compute=true}
$S K$、$K I$、$C = \lambda x.\lambda y.\lambda z.x z y$、$B = \lambda x.\lambda y.\lambda z.x(y z)$、および $\lambda x.\lambda y.x(\lambda z.y)$ の主なタイプを、$I = \lambda x.x$ を使用して、$C$ と $B$ については手動で、5 つすべてについて `go run ./F7/stlc/cmd/stlc -infer` を使用して見つけます。 5 つのタイプのうち、相互のインスタンスはどれですか?
:::

::: exercise exr:stlc-tower-count {level=2 compute=true}
$2_{o \to o}\,3_o$、$3_{o \to o}\,2_o$、$3_{o \to o}\,3_o$ ($3_A = \lambda f{:}A \to A.\lambda x{:}A.f(f(f x))$) という条件でコマンド `stlc -weak` を使用して、@alg:stlc-normalize の戦略を実行します。各項について、ステップ数、最初の 4 つのステップのペア、正規形の数値を与えます。 $\overline{m}\,\overline{n}$ が $\overline{n^m}$ になるという規則に照らして数値をチェックします。
:::

::: exercise exr:stlc-lean-numerals {level=2 lean=true}
Lean では、`Num (α : Type) := (α → α) → α → α`、暗黙的な型を持つ数値 `two` および `four`、および各自然数の数値を与える関数 `num : Nat → Num α` を定義します。 `two (α := Nat → Nat) two = (four : Num Nat)` を `rfl` で証明します。 `pow (m : Num (α → α)) (n : Num α) : Num α := m n` を定義し、その 2 つの値を `rfl` でチェックします。次に、`two (α := Nat) two` を試し、@sec:stlc-weak でエラーを説明します。
:::

::: lean exr:stlc-lean-numerals
:::

::: exercise exr:stlc-strengthening {level=3}
@prop:stlc-weakening のパート 3 を証明します。$\Gamma \vdash M : A$ と $\Gamma'$ が $\operatorname{FV}(M)$ の変数を持つ $\Gamma$ の一部である場合、$\Gamma' \vdash M : A$ になります。
:::

::: exercise exr:stlc-unify-size {level=3}
$D = \lambda y.\lambda f.f y y$ とし、$D$ の $k$ コピーを含む $M_k = \lambda x.D(D(\cdots(D x)\cdots))$ とします。

1. $D$ のプリンシパル タイプが $\alpha \to (\alpha \to \alpha \to \beta) \to \beta$ であり、$M_k$ のサイズが $8k + 2$ であることを示します。
2. $M_k$ の主型に $3 \cdot 2^k - 1$ 回の型変数があることを証明します。したがって、ツリーとして書き出された主要な型は、項よりも指数関数的に大きくなる可能性があります。
3. $M_1$、$M_2$、$M_3$の種類は`stlc -infer`で確認してください。
:::

::: exercise exr:stlc-creation {level=3}
$M = \lambda x{:}o \to o.3_o(2_o\,x)$ とし、$3_o$ を @exr:stlc-tower-count と同様にします。

1. $M$ の冗長性とその次数、および $(d, n)$ のペアを検索します。
2. 次数 $d$ の左端の redex を縮約し、新しい用語に $(d, n + 1)$ のペアがあることを示します。
3. @thm:stlc-weak-normalization の証明が、内部にその次数の redex を持たずに最大次数の redex を契約するすべての戦略に対して機能することを証明します。次に、最も右から始まる最大次数の Redex がそのような Redex であることを証明します。
:::

::: exercise exr:stlc-products {level=3}
プロダクト タイプ $A \times B$、@sec:stlc-rules のペアと射影を矢印のみを使用して微積分に追加し、β の横にステップ $\operatorname{fst} \langle M, N \rangle \to M$ および $\operatorname{snd} \langle M, N \rangle \to N$ を追加します。

1. @prop:stlc-generation および @thm:stlc-subject-reduction を新しい用語まで拡張します。
2. 抽象化でもペアでもない場合、用語を中立と呼び、$\mathrm{Red}_{A \times B}$ を $\operatorname{fst} M \in \mathrm{Red}_A$ および $\operatorname{snd} M \in \mathrm{Red}_B$ を含む用語のセット $M$ とします。 $A \times B$ の CR1 から CR3 を証明します。
3. $M \in \mathrm{Red}_A$ と $N \in \mathrm{Red}_B$ のとき $\langle M, N \rangle \in \mathrm{Red}_{A \times B}$ であることを証明し、@thm:stlc-tait と @thm:stlc-strong-normalization を拡張します。
:::

::: exercise exr:stlc-extended {level=3}
@thm:stlc-schwichtenberg の一方向を証明します。すべての拡張多項式は $N$ で定義できます。 @sec:stlc-expressive の $\mathit{add}$、$\mathit{mul}$、$\mathit{zero}$ という用語と、@chk:stlc-expressive の $\mathit{nz} = \lambda n{:}N.\lambda f{:}o \to o.\lambda x{:}o.n\,(\lambda y{:}o.f x)\,x$ という用語を使用し、和と積で $\operatorname{ifzero}(f, g, h)$ を書きます。
:::

::: exercise exr:stlc-tait1967 {level=4 source=tait1967}
ゲーデルのシステム T は、基本型 $\mathbb{N}$、定数 $0$、$S$、$R_A$、および β の横に 2 つのステップ $R_A$ を備えた @sec:stlc-expressive の微積分です。システム T のすべての型付き項が強力に正規化されていることを証明します。 $S$ および $R_A$ は、常にすべての引数とともに $S\,n$ および $R_A\,a\,g\,n$ として記述します。 $\mathrm{Red}_{\mathbb{N}} = \mathrm{SN}$ を例に挙げ、それが抽象化ではない場合、$0$ ではなく、$S\,n$ 形式でもない場合は中立項と呼び、すべての $a \in \mathrm{Red}_A$、$g \in \mathrm{Red}_{\mathbb{N} \to A \to A}$、および $n \in \mathrm{SN}$ について $R_A\,a\,g\,n \in \mathrm{Red}_A$ であることを示します。 $n$ の通常形式のシンボル $S$ の数に関する帰納法内で $\nu(a) + \nu(g) + \nu(n)$ に関する帰納法を使用し、2 番目の帰納法が必要な場所を言います。
:::

::: exercise exr:stlc-milner {level=4 source=milner1978}
純粋な項を $\operatorname{let} x = N \operatorname{in} M$ で拡張すると、$M[x := N]$ になります。型スキームは $\forall \alpha_1 \dots \alpha_n.A$ で、コンテキストは各変数に型スキームを与えます。ルールは var で、$x$ にそのスキームのインスタンスを与え、型には ${\to}\mathrm{I}$ と ${\to}\mathrm{E}$ を与えます。
$$ \dfrac{\Gamma \vdash N : A \quad \Gamma, x : \forall \vec{\alpha}.A \vdash M : B}{\Gamma \vdash \operatorname{let} x = N \operatorname{in} M : B}\ \mathrm{let}, $$
ここで、$\vec{\alpha}$ は、$\Gamma$ では自由ではない $A$ の型変数です。

1. $\vdash \operatorname{let} i = \lambda x.x \operatorname{in} i\,i : \alpha \to \alpha$を導き出します。
2. 閉じた $N$ に対して、$N$ に型があり、$\operatorname{let}$ のない $M$ に対して $\vdash M[x := N] : B$ が成立する場合、$\vdash \operatorname{let} x = N \operatorname{in} M : B$ が正確に成立することを証明します。
3. @alg:stlc-infer を $\operatorname{let}$ に拡張します。最初に $N$ の主な型を推論し、その自由変数を一般化し、$M$ 内の $x$ の出現ごとに新しいインスタンスを与えます。これがミルナーのアルゴリズム W です。
:::
