---
title: 「メタ理論」
---

第 7 章のメタ理論は微積分に引き継がれ、定数と再帰関数に追加する 2 つのケースと、ここで説明する 1 つの難しい定理である正規化が含まれます。

::: theorem thm:cic-confluence (Confluence) {lean="none: the proof of confluence for beta, delta and iota with eta on typed terms is long"}
1. β ステップ、δ ステップ、ι ステップの関係 $\to$ はすべての項で合流します。したがって、η を使用しない変換では、$A$ と $B$ が共通の項になるときに、$A \equiv B$ が成り立ちます。
2. η 方程式を使用すると、合流は系の型付き項 @thm:cic-sn では成立しますが、型なし項 [@werner1994] では失敗します。
:::

第 1 部のアイデアは、第 1 章の Church と Rosser の証明の並行還元です。ステップが重複することはありません。β-redex は先頭に λ を持ち、δ-redex は定義を持ち、ι-redex は大前提としてコンストラクターを持つ再帰子を持ちます。各左側には各変数が 1 回ずつ含まれます。このようなシステムは、同じ方法でコンフルエントになります。 η 方程式は、型なしの項でこれを破ります。項 $\lambda x{:}A.\,(\lambda y{:}B.\,y)\,x$ は、λ での β ステップによる $\lambda x{:}A.\,x$ と、η による $\lambda y{:}B.\,y$ です。 $A$ と $B$ が異なる通常タイプである場合、2 つの結果には共通のリダクションがありません。型付き用語では $A \equiv B$ となり、Werner は正規化後の型付き用語の合流を証明します。

パート 1 は Π 単射を示します。η を使用しない変換で $\Pi x{:}A.B \equiv \Pi x{:}A'.B'$ の場合、両方とも 1 つの Π 型に還元されるため、$A \equiv A'$ と $B \equiv B'$ になります。また、$u = v$ に対してのみ $\mathrm{Sort}\,u \equiv \mathrm{Sort}\,v$ であることも示しています。 @lem:dept-pts-basic の置換補題、生成、型の型指定は、β 等式の $\equiv$ と定数規則のケースを使用して、同じ証明を持つ微積分に当てはまります。

::: theorem thm:cic-subject-reduction (Subject reduction) {lean="none: this library has only the case of a fragment with simple types and Nat, not the full calculus"}
$\mathcal{E}; \Gamma \vdash t : C$ と $t \to t'$ の場合は、$\mathcal{E}; \Gamma \vdash t' : C$。
:::

::: proof
η なしの変換について証明します。ここで、Π-単射は @thm:cic-confluence のパート 1 から来ています。 η の場合、Π 単射が必要ですが、パート 2 では @thm:cic-sn のシステムに対してのみ与えられます。導出上の帰納法により、ステップが$t$の一部内にある場合は@thm:dept-subject-reductionのようになります。帰納法仮説はパーツを再度型付けし、ルールは同じ型、またはそれと変換可能な型に適用されます。ステップが根本にある 3 つのケースが残っています。

β ステップ $(\lambda x{:}A.b)\,a \to_\beta b[x := a]$ は @thm:dept-subject-reduction のようになります。生成では、$\Pi x{:}A'.B' \equiv \Pi x{:}A.B$ では $\Gamma, x : A' \vdash b : B'$、$C \equiv B[x := a]$ では $\Gamma \vdash a : A$ が与えられます。 Π単射は $A \equiv A'$ と $B \equiv B'$ を与え、置換補題は $b[x := a] : B'[x := a]$ を与え、これは $C$ に変換されます。

$\mathcal{E}$ の定義 $c : A := d$ に対するδステップ $c \to_\delta d$。生成は$C \equiv A$になります。環境はよく形成されているため、$c$ の前の $\mathcal{E}$ の部分で $d : A$、したがって弱体化することで $\mathcal{E}$ と $\Gamma$ になり、変換すると $d : C$ になります。

ιステップの$T.\mathrm{rec}\,\vec{p}\,M\,\vec{f}\,\vec{\imath}\,(c_j\,\vec{q}\,\vec{a}) \to_\iota f_j\,\vec{a}\,\vec{h}$。アプリケーション上で生成すると、部品の種類と$C \equiv M\,\vec{\imath}\,(c_j\,\vec{q}\,\vec{a})$が得られます。これは @thm:indt-recursor-type の場合で、右側が $M\,\vec{e}\,(c_j\,\vec{p}\,\vec{a})$ 型で、$c_j$ が与えるインデックスが $\vec{e}$ であることを示しています。大前提の型は $T\,\vec{q}\,\vec{e} \equiv T\,\vec{p}\,\vec{\imath}$ で、@thm:cic-confluence のパート 1 で引数が変換可能になっているので、$\vec{q} \equiv \vec{p}$ と $\vec{e} \equiv \vec{\imath}$ と 2 つの型が変換可能です。
:::

::: proposition prop:cic-unique-type (型の一意性)
$\mathcal{E}; \Gamma \vdash t : A$ と $\mathcal{E}; \Gamma \vdash t : B$ の場合は、$A \equiv B$。
:::

::: proof
$t$ の誘導により、生成付き。ソート $\mathrm{Sort}\,u$ には、$\mathrm{Sort}\,(u+1)$ と変換可能な型、$\Gamma$ の型を持つ変数、および $\mathcal{E}$ の型を持つ定数があります。 $\Pi x{:}A_0.B_0$ の場合、どちらのタイプも $\mathrm{Sort}\,(\mathrm{imax}(u, v))$ ソートで変換可能です。ここで、$u$ と $v$ は、$A_0$ と $B_0$ のソートのレベルです。帰納法仮説によれば、これらの種類は変換可能であるため、それらのレベルは @thm:cic-confluence のパート 1 によって等しくなります。 $\lambda x{:}A_0.b$ の場合、$b$ のタイプ $B$ については、$\Pi x{:}A_0.B$ と両方のタイプが変換可能であり、これらは帰納法仮説によって変換可能です。 $f\,a$ の場合、$f$ の両方のタイプは Π タイプと変換可能であり、帰納法仮説によって相互に変換可能です。 Π単射により、変換可能なコドメイン $B$ と $B'$、そして $B[x := a] \equiv B'[x := a]$ が得られます。
:::

::: lean prop:cic-unique-type
:::

次の定理は難しい定理です。第 6 章と同様に、構文計算 (@thm:dept-coc-sn) の強力な正規化では、簡約可能性の候補を使用します。$\square$ への再帰子は再帰によって型を定義するため、候補も再帰によって定義する必要があります。ヴェルナーは、次のシステムについて、論文の中でこれを行いました。

::: theorem thm:cic-sn (Strong normalization, after Werner) {lean="none: the proof of strong normalization for the calculus with inductive types is long"}
@def:cic-inductive および $*$ への再帰関数を満たす $*$ の帰納型を使用した @def:dept-coc の構築の計算を考えてみましょう。コンストラクターが $\square$ の型の引数をとらない各帰納型の $\square$ にリカーサーを追加します。 β、ι、η による変換では、型を持つすべての項が $\to$ [@werner1994] に対して強く正規化されます。
:::

$\square$ への再帰は強力な消去法です。この定理は、この章の階層 $\mathrm{Sort}\,u$、Coq 理論、または Lean 理論をカバーしていません。 Lean の場合は失敗します (@prop:cic-abel-coquand による)。定義では何も追加されません。最後の宣言から最初の宣言まで、各定数をその値で置き換えます。その後、各δステップは消滅し、他の各ステップは少なくとも 1 つのステップになり、各定義ではその前の定数のみが使用されるため、連続するδステップの数は有限になります。

::: theorem thm:cic-decidable (決定可能な型チェック)
$\mathcal{E}$ を、@thm:cic-sn や @thm:cic-confluence のように、すべての入力された用語が強力に正規化され、入力された用語が合流しているシステムの適切な環境であるとします。次に、コンテキスト $\Gamma$ と用語 $t$ および $A$ については、$\mathcal{E}; \Gamma \vdash t : A$ かどうかが決定可能であり、$\mathcal{E}$ で宣言が許容されるかどうかも決定可能です。
:::

::: proof
@thm:dept-decidable のパート 3 の証明が引き継がれます。下から順に読み取ったルールにより、$t$ の型を推測します。ソート、変数、定数には型があります。 Π については、2 つの部分の種類を推測し、$\mathrm{imax}$ を取得します。 λ については、物体の型を推測します。 $f\,a$ の場合、$f$ の型を Π 型 $\Pi x{:}A'.B$ に還元し、$a$ の型を推測し、それが $A'$ と変換可能であることをテストし、$B[x := a]$ を返します。各ステップは生成のケースであるため、$t$ に型がある場合に検出された型が存在し、@prop:cic-unique-type までにそれが変換までの唯一の型になります。このアルゴリズムは、入力された、入力された用語のタイプのみを削減するため、各削減は終了します。 2 つの型付き項の変換テストでは、両方を正規形式に変換し、それらを η およびバインドされた変数の名前まで比較します。合流により$\equiv$が決まります。次に、$\mathcal{E}; \Gamma \vdash t : A$ は、$A$ にソートがあり、見つかった型が $A$ と変換可能である場合に正確に当てはまります。

宣言の場合、@def:cic-inductive の条件 1、2、および 5 は型チェックとレベルの比較です。条件 3 と 4 は、第 8 章のプログラムが実行するコンストラクターの構文に関するテストです。
:::

::: lean thm:cic-decidable
:::

次のセクションのカーネルは完全正規形には還元されません。弱い頭部正規形を使用して部分を比較するため、より高速で、入力された用語に対して同じ答えが得られます。その一種の階層は @thm:cic-sn の外側にあるため、@rem:dept-sn-hypothesis と同様に、その終了は強力な正規化の仮説に基づいています。
