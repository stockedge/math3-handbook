---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:dept-why
1. `Fin 3` は項 `3` を保持し、`(n : Nat) → Fin (n + 1)` では結果の型は引数 `n` に依存します。 `Nat → Nat` には依存関係がなく、`(α : Type) → α → α` はシステム F と同様に型に依存します。
2. $\mathrm{cons}\,\mathrm{zero} : \mathrm{Nat} \to \mathrm{Vec}\,\mathrm{zero} \to \mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$。
:::

::: answer chk:dept-pi
1. $\Pi\mathrm{E}$ と $\mathrm{zero}$ を組み合わせると、$\mathrm{cons}\,\mathrm{zero} : \mathrm{Nat} \to \mathrm{Vec}\,\mathrm{zero} \to \mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$ になります。アローケースを $\mathrm{zero} : \mathrm{Nat}$ と $\mathrm{nil} : \mathrm{Vec}\,\mathrm{zero}$ で 2 回使用すると、$\mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$ になります。
2. いいえ。変数 $n$ は $\mathrm{Vec}\,n \to \mathrm{Nat}$ では無料です。インナータイプ$\mathrm{Vec}\,n \to \mathrm{Nat}$はアローです。
3. 型 $\mathrm{Vec}\,n$ は、$n$ が宣言される前に $n$ という名前を付けるため、その前のコンテキストでは型ではありません。
:::

::: answer chk:dept-sigma
1. $\mathrm{fst}\,(\mathrm{zero}, \mathrm{nil}) : \mathrm{Nat}$ および $\mathrm{snd}\,(\mathrm{zero}, \mathrm{nil}) : \mathrm{Vec}\,(\mathrm{fst}\,(\mathrm{zero}, \mathrm{nil}))$ ($\mathrm{Vec}\,\mathrm{zero}$ と変換可能)。
2. `PSigma`、`Subtype`、`Exists`。それぞれの最初の部分には、`Sort u` の型があり、`Prop` の場合もあります。 `Sigma` には `Type` の両方の部分が必要です。
:::

::: answer chk:dept-cube
1. 種類 $\mathrm{Nat} \to *$ は、種類に対する型の Π であるため、$(*, \square)$ が必要です。 $\lambda P$、$\lambda P2$、$\lambda P\underline{\omega}$、$\lambda C$のコーナーにあります。
2. タイプは $(* \to *) \to *$ で、$* \to *$ とこのタイプの両方にルール $(\square, \square)$ が必要で、他のルールは必要ありません。したがって、この用語には $\lambda\underline{\omega}$、$\lambda\omega$、$\lambda P\underline{\omega}$、$\lambda C$ というタイプがあります。
3. ソートは、公理 $s : s'$ が型を与える場合にのみ型を持ちます。唯一の公理は、左側に $*$ を持つ $* : \square$ です。
:::

::: answer chk:dept-coc
1. ある意味$*$。 $\lambda C$ では、ルールは $(s_1, s_2, s_2)$ で、本体 $P$ はソート $*$ を持つため、ルール $(\square, *)$ は製品をタイプにします。これが $*$ の予測不可能性です。
2. $A \vee B := \Pi C{:}*.\,(A \to C) \to (B \to C) \to C$。
3. $\mathrm{Eq}\,A : A \to A \to *$ と、この種類の両方の製品は、ルール $(*, \square)$ に従って、タイプから種類に移行します。
:::

::: answer chk:dept-checking
1. その結論には前提と同じ用語が含まれているため、用語の形式はそれをいつ使用するかを示しません。
2. $x\,y$ ($x$ のコンテキストに Π 型がある場合)、および $A \to A$ を推測する注釈付きの用語。裸の λ のみを確認できます。
3. 新しい変数 $x'$ でクロージャを呼び出し、$\lambda x'.\,x'$ を返します。
:::

::: answer chk:dept-lean
1. $\Pi \alpha{:}\mathrm{Type}\,u.\,\Pi n{:}\mathrm{Nat}.\,\Pi m{:}\mathrm{Nat}.\,\mathrm{Vector}\,\alpha\,n \to \mathrm{Vector}\,\alpha\,m \to \mathrm{Vector}\,\alpha\,(n + m)$。
2. メタ変数 ${?}\alpha$、${?}n$、${?}m$ を解決し、$\mathrm{Nat}$、$2$、$3$ を取得します。カーネルは、適切なソリューションを使用して用語をチェックします。
3. はい。 `n + 1 + 0` は `n + 1` に計算されるため、変換ルールが適用されます。
:::

## ソリューション

::: solution exr:dept-replicate
タイプは$\mathrm{replicate} : \Pi n{:}\mathrm{Nat}.\,\mathrm{Nat} \to \mathrm{Vec}\,n$です。 $\mathrm{succ}\,\mathrm{zero} : \mathrm{Nat}$ なので、ルール $\Pi\mathrm{E}$ により $\mathrm{replicate}\,(\mathrm{succ}\,\mathrm{zero}) : (\mathrm{Nat} \to \mathrm{Vec}\,n)[n := \mathrm{succ}\,\mathrm{zero}]$、つまり $\mathrm{Nat} \to \mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$ が得られます。 $\mathrm{zero} : \mathrm{Nat}$ を使用した 2 番目の使用では、バインドされた変数がコドメイン内で自由ではなく、$\mathrm{replicate}\,(\mathrm{succ}\,\mathrm{zero})\,\mathrm{zero} : \mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$ になります。
:::

::: solution exr:dept-arrow
@prop:dept-arrow、$\Pi x{:}A.B$とは、$B$で$x$が空いていない場合の矢印です。

1. 矢印ではありません: $n$ は $\mathrm{Vec}\,n$ では無料です。
2. 矢印: $\mathrm{Nat} \to \mathrm{Nat}$。
3. 矢印: $\mathrm{Vec}\,\mathrm{zero} \to \mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$。
4. 矢印ではありません: $A$ は $A \to A$ では無料です。インナータイプ$A \to A$はアローです。
:::

::: solution exr:dept-pair-projections
$\Sigma\mathrm{E}_1$、$\mathrm{fst}\,p : \mathrm{Nat}$ による。 $\Sigma\mathrm{E}_2$、$\mathrm{snd}\,p : (\mathrm{Vec}\,n)[n := \mathrm{fst}\,p] = \mathrm{Vec}\,(\mathrm{fst}\,p)$ による。ルール $\mathrm{fst}\,(a, b) \to a$ は $\mathrm{fst}\,p \to \mathrm{succ}\,\mathrm{zero}$ を与え、変換は合同なので $\mathrm{Vec}\,(\mathrm{fst}\,p) \equiv \mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$ になります。
:::

::: solution exr:dept-corner
1. $F\,(F\,X) : *$。 $X : *$ に対する抽象化は、ルール $(\square, \square)$ により型 $* \to *$ を与え、$F$ に対する抽象化は、同じルールにより $(* \to *) \to * \to *$ を与えます。最小のコーナーは$\lambda\underline{\omega}$です。
2. $(*, *)$による$P\,x \to P\,x : *$。 $x : A$ を抽象化すると、$(*, \square)$ によって $A \to *$ が得られます。ドメイン $A \to *$ のソートは $\square$ であるため、$P$ を抽象化すると、$(\square, \square)$ によって $(A \to *) \to A \to *$ が得られます。最小のコーナーは$\lambda P\underline{\omega}$です。
3. $\Pi Z{:}*.\,(X \to Y \to Z) \to Z : *$ by $(\square, *)$、2 つの抽象化により $* \to * \to *$ by $(\square, \square)$ が得られます。最小のコーナーは$\lambda\omega$です。
:::

::: solution exr:dept-elim-from-proj
$\Gamma, z : \Sigma x{:}A.B \vdash C : s$、$\Gamma, x : A, y : B \vdash c : C[z := (x, y)]$、$\Gamma \vdash p : \Sigma x{:}A.B$ とします。投影により、$\mathrm{fst}\,p : A$ および $\mathrm{snd}\,p : B[x := \mathrm{fst}\,p]$ が得られます。 $x$ を代入し、次に $y$ (@lem:dept-pts-basic) を代入すると、次のようになります。
$$ \Gamma \vdash c[x := \mathrm{fst}\,p, y := \mathrm{snd}\,p] : C[z := (\mathrm{fst}\,p, \mathrm{snd}\,p)]. $$
η則と合同により、$C[z := (\mathrm{fst}\,p, \mathrm{snd}\,p)] \equiv C[z := p]$。前提条件内の $C$ への置換は $\Gamma \vdash C[z := p] : s$ となるため、変換すると $\Sigma\mathrm{E}$ の型 $C[z := p]$ が得られます。 $p = (a, b)$ のペアでは、項は 2 つの射影規則 (エリミネータの計算規則) によって $c[x := a, y := b]$ に減縮されます。

η ルールがないと、型は失敗します。 Σ タイプのファミリー $P$、$C = P\,z$、および変数 $p$ を考えます。次に、$P\,(\mathrm{fst}\,p, \mathrm{snd}\,p)$ と $P\,p$ は別個の標準形式であるため、@thm:dept-decidable では変換できません。
:::

::: solution exr:dept-place
システム F は $\lambda 2$ で、ルールは $(*, *)$ および $(\square, *)$ です。 $\lambda X{:}*.\,\lambda x{:}X.\,x$ という用語には $(\square, *)$ が必要なので、$\lambda{\to}$ には型がありません。システム $F\omega$ は $\lambda\omega$ で、$(*, *)$、$(\square, *)$、$(\square, \square)$ があります。 @exr:dept-corner のパート 3 の $\lambda X{:}*.\,\lambda Y{:}*.\,\Pi Z{:}*.\,(X \to Y \to Z) \to Z$ という用語には、$(\square, *)$ と $(\square, \square)$ の両方が必要なので、$\lambda 2$ または $\lambda\underline{\omega}$ には型がありません。 LFは$\lambda P$で、$(*, *)$と$(*, \square)$があります。 $A : *$ のコンテキストでは、$\lambda x{:}A.\,A$ という用語は $A \to *$ 型を持ち、これには $(*, \square)$ が必要なので、$\lambda{\to}$ には型がありません。 @sec:dept-cube での @alg:dept-pts の実行により、最初と最後が確認されます。
:::

::: solution exr:dept-conversion
型は通常の形式に保たれるため、指定された型は 1 β ステップで $\mathrm{Vec}\,(\mathrm{succ}\,(\mathrm{succ}\,\mathrm{zero}))$ になります。この項は λ またはペアではないため、モードの変更が適用され、チェッカーはその型を推測します。定数の規則により、$\mathrm{cons} \Rightarrow \Pi n{:}\mathrm{Nat}.\,\mathrm{Nat} \to \mathrm{Vec}\,n \to \mathrm{Vec}\,(\mathrm{succ}\,n)$ が与えられます。適用ルールは $\mathrm{succ}\,\mathrm{zero} \Leftarrow \mathrm{Nat}$ をチェックして推測します
$$ \mathrm{cons}\,(\mathrm{succ}\,\mathrm{zero}) \Rightarrow \mathrm{Nat} \to \mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero}) \to \mathrm{Vec}\,(\mathrm{succ}\,(\mathrm{succ}\,\mathrm{zero})). $$
さらに 2 つのアプリケーションが $\mathrm{zero} \Leftarrow \mathrm{Nat}$ と $\mathrm{cons}\,\mathrm{zero}\,\mathrm{zero}\,\mathrm{nil} \Leftarrow \mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$ をチェックし、最後は @fig:dept-conversion と同様です。この用語は $\mathrm{Vec}\,(\mathrm{succ}\,(\mathrm{succ}\,\mathrm{zero}))$ を推測します。モードの外側の変更は、それを指定されたタイプと比較します。記述されているように、指定された型はリデックスを保持しますが、推論された型は保持しないため、これは、異なる 2 つの型を使用した変換ルールの使用です。モードの他のすべての変更は等しい条件を比較します。
:::

::: solution exr:dept-exists-snd
1. 2 番目の投影は、タイプ $(\exists n{:}\mathrm{Nat}.\,P\,n) \to \mathrm{Nat}$ の用語 $w$ に対する用語 $\mathrm{snd}' : \Pi h{:}(\exists n{:}\mathrm{Nat}.\,P\,n).\,P\,(w\,h)$ になります。 $h$ の証人に $P$ の証明を与えるため、$w$ は証人 $w\,\langle n, q\rangle = n$ を返さなければなりません。したがって、$w$ は最初の投影です。 $P\,n := \mathrm{True}$ の場合、@prop:dept-exists は、$w$ に $w\,\langle n, \mathrm{trivial}\rangle = n$ がないことを示します。したがって、第 2 の突起のタイプを形成することはできません。
2. このメッセージは、再帰関数 `Exists.casesOn` は `Prop` にのみ削除できることを示しています。これは、@sec:dept-sigma の `Exists` の制限を強制法します。そのエリミネーターは、命題である $C$ 型の項のみを与えます。ここで、$C$ は `Nat` ですが、これは命題ではありません。
3. 証明は`fun ⟨n, hn⟩ => ⟨n, by omega⟩`です。証人は命題の証明を構築するために使用され、エリミネーターはそれを許可します。
:::

::: solution exr:dept-leibniz
しましょう
$$ \mathrm{sym} := \lambda A{:}*.\,\lambda x{:}A.\,\lambda y{:}A.\,\lambda h{:}\mathrm{Eq}\,A\,x\,y.\ h\,(\lambda z{:}A.\,\mathrm{Eq}\,A\,z\,x)\,(\mathrm{refl}\,A\,x). $$
コンテキスト $A : *, x : A, y : A$ では、タイプ $\mathrm{Eq}\,A\,x\,y$ は $\Pi P{:}A \to *.\,P\,x \to P\,y$ に変換されます。プロパティ $Q := \lambda z{:}A.\,\mathrm{Eq}\,A\,z\,x$ のタイプは $A \to *$ です。つまり、$h\,Q : Q\,x \to Q\,y$、βで変換すると$\mathrm{Eq}\,A\,x\,x \to \mathrm{Eq}\,A\,y\,x$になります。 $\mathrm{refl}\,A\,x : \mathrm{Eq}\,A\,x\,x$ 以降、ボディのタイプは $\mathrm{Eq}\,A\,y\,x$ となり、抽象化によってエクササイズのタイプが決まります。 Lean では同じ用語は `fun h => h (fun z => Leibniz z x) (Leibniz.refl x)` です。
:::

::: solution exr:dept-nbe-hand
自由変数 $y$ はニュートラル値 $y$ に送信されます。 $\lambda x\,y.\,x$ を評価するとクロージャが得られます。引数の評価によりニュートラル $y$ が得られ、呼び出しにより本体 $\lambda y.\,x$ が評価され、$x$ がニュートラル $y$ に送信されます。値は $\lambda y.\,x$ のクロージャ $c$ で、$x$ は空き $y$ です。リードバックにより、$y$ が使用中であることが判明したため、新しい名前 $y'$ を取得し、ニュートラル $y'$ で $c$ を呼び出します。ボディ $x$ はニュートラル $y$ を示し、これを読み取ると $y$ となります。結果は$\lambda y'.\,y$です。名前が $y$ の場合、結果は $\lambda y.\,y$ となり、アイデンティティ: バインドされた変数は自由変数 (@def:ulc-substitution) をキャプチャします。
:::

::: solution exr:dept-compute
`examples` フォルダーからのコマンドは `go run ./F7/dept/cmd/dept -check "λn v. cons n zero v" -type "Π(n : Nat). Vec n → Vec (succ n)"` で、`-check "(one, cons zero zero nil)" -type "Σ(n : Nat). Vec n"` と同じです。 Π の例では、17 行 (6 行がチェック、7 行が推論、4 行が変換ステップ) を出力します。その最初の行は次のとおりです

```text
check λn. λv. cons n zero v ⇐ Π(n : Nat). Vec n → Vec (succ n)
  check λv. cons n zero v ⇐ Vec n → Vec (succ n)
    check cons n zero v ⇐ Vec (succ n)
      infer cons n zero v ⇒ Vec (succ n)
```

Σ の例では、19 行を出力します (6 行がチェック、8 行が推論、5 行が変換ステップ)。その 5 行目と 6 行目は次のとおりです。

```text
  check cons zero zero nil ⇐ Vec (succ zero)
    infer cons zero zero nil ⇒ Vec (succ zero)
```

ペアのルールは、2 番目の部分を $(\mathrm{Vec}\,n)[n := \mathrm{one}] = \mathrm{Vec}\,\mathrm{one}$ と照合します。 $\mathrm{one}$ の値はその定義の値であるため、型は $\mathrm{Vec}\,(\mathrm{succ}\,\mathrm{zero})$ として出力され、最後の変換ステップで推論された型と比較されます。 δルールによって型が変化したもの。
:::

::: solution exr:dept-sr-sigma
証明には 3 つの事実が使用され、@lem:dept-pts-basic の証明が使用されます。世代: $\Gamma \vdash (a, b) : C$ の場合、一部の $A'$ および $B'$ については、$\Gamma \vdash a : A'$、$\Gamma \vdash b : B'[x := a]$、および $C \equiv \Sigma x{:}A'.B'$。 $\Gamma \vdash \mathrm{fst}\,p : C$の場合、$\Gamma \vdash p : \Sigma x{:}A.B$と$C \equiv A$。 $\Gamma \vdash \mathrm{snd}\,p : C$の場合、$C \equiv B[x := \mathrm{fst}\,p]$も同様です。単射: $\Sigma x{:}A.B \equiv \Sigma x{:}A'.B'$ は、$A \equiv A'$ と $B \equiv B'$ を与えます。これは、2 つの共通の還元が @thm:dept-decidable によるΣ型であるためです。

$\Gamma \vdash \mathrm{fst}\,(a, b) : C$ にしましょう。生成では、$C \equiv A$ で $\Gamma \vdash (a, b) : \Sigma x{:}A.B$ が生成され、次に $\Sigma x{:}A'.B' \equiv \Sigma x{:}A.B$ で $\Gamma \vdash a : A'$ が生成されます。単射は $A' \equiv A \equiv C$ を与えます。型が型付けされるのと同じように、型 $C$ も型付けされるため、変換すると $\Gamma \vdash a : C$ が得られます。

$\Gamma \vdash \mathrm{snd}\,(a, b) : C$ にしましょう。以前と同様に、$\Gamma \vdash b : B'[x := a]$ と $B' \equiv B$ および $C \equiv B[x := \mathrm{fst}\,(a, b)]$。 $\mathrm{fst}\,(a, b) \to a$と$\equiv$は合同なので$B'[x := a] \equiv B[x := a] \equiv C$となり、変換すると$\Gamma \vdash b : C$となります。項内のステップは、β 等式の代わりに $\equiv$ を使用して、@thm:dept-subject-reduction の証明のように処理されます。
:::

::: solution exr:dept-decidable-go
$A$ と $B$ を、値 $a$ と $b$ を持つ型付きタイプとします。評価では、各自由変数がそれ自体に送信され、定義された各定数がその定義の値 (δ ステップ) に送信されるため、δ を追加しても @prop:dept-nbe が成り立ちます。証明では、δ ステップを β ステップのように扱います。 $A$ および $B$ という用語は、@rem:dept-sn-hypothesis の仮説によって強く正規化されています。したがって、`Quote` は通常の形式を返します。セット `used` はスコープ内のすべての名前を保持するため、新しい名前ではキャプチャが行われず、`Alpha` は結果をバインドされた名前まで比較します。 @thm:dept-decidable のパート 2 では、$A \equiv B$ のときに `conv` は正確に「はい」と答えます。

2 番目の部分では、$(\lambda x.\,y)\,\Omega$ を $\Omega = (\lambda x.\,x\,x)\,(\lambda x.\,x\,x)$ と組み合わせます。その標準形式は $y$ ですが、`Eval` は最初に引数 $\Omega$ を計算し、その計算は停止しません。失敗するステップは、@prop:dept-nbe の証明における終了です。クロージャーの呼び出しによって項からの無限の縮小が形成されますが、これは項が強く正規化されていないため可能です。
:::

::: solution exr:dept-bidir-annotate
ドメインを削除し、注釈を追加して、$t$ の $t^\dagger$ を記述します。適用された各 λ またはタイプ $T$ の射影されたペア $u$ は $(u' : T')$ になります。ここで、$u'$ は内部に同じ変更が加えられた $u$ であり、$T'$ は $T$ の通常形式です。これらには Π 型と Σ 型があり、ソートがないため、標準形式の型は決して λ またはペアではありません。したがって、$T'$ はソート、Π タイプ、Σ タイプ、または中立項であり、@thm:dept-bidirectional のパート 2 の証明は、それがそのソートを推測することを示しています。

$t$ の帰納法により、$\Gamma \vdash t : A$ が各 $A' \equiv A$ に対して $\Gamma \vdash t^\dagger \Leftarrow A'$ を与えることを証明します。また、$t$ が λ またはペアではない場合、$t^\dagger$ は $A$ と変換可能な型を推測することも証明します。変数、λ、ペア、ソート、Π型、Σ型の場合は、@thm:dept-bidirectionalのパート2の証明のものです。 $f$ が λ ではないアプリケーション $f\,u$ の場合、帰納法仮説は $f^\dagger$ の型を推測し、このケースは中立項と同様になります。 $f$ が $T$ タイプの λ の場合、$f^\dagger = (f' : T')$。ここで、$T'$ はソートを推論し、帰納法仮説は $T' \equiv T$ 以降の $f' \Leftarrow T'$ をチェックします。したがって、注釈のルールは Π 型である $T'$ を推測し、適用ルールは以前と同様に適用されます。注釈付きペアの投影はΣ型と同じです。モードの変更により、チェックのためのクレームが与えられます。
:::

::: solution exr:dept-fomega
システム $F\omega$ には、種類 $K ::= * \mid K \to K$、タイプ $A ::= X \mid A \to A \mid \forall X{:}K.\,A \mid \lambda X{:}K.\,A \mid A\,A$、および用語 $x$、$\lambda x{:}A.\,t$、$t\,u$、$\Lambda X{:}K.\,t$、および $t\,A$ があります。種類に対して $|*| = *$ と $|K \to K'| = |K| \to |K'|$ を定義します。タイプについては、$|X| = X$、$|A \to B| = |A| \to |B|$、$|\forall X{:}K.\,A| = \Pi X{:}|K|.\,|A|$、$|\lambda X{:}K.\,A| = \lambda X{:}|K|.\,|A|$、および $|A\,B| = |A|\,|B|$。および $|\Lambda X{:}K.\,t| = \lambda X{:}|K|.\,|t|$、$|t\,A| = |t|\,|A|$。変数、λ、および項の適用については同じ場合があります。 $F\omega$ のコンテキストは、宣言ごとにマップされます。

導出の帰納法による: $\vdash |K| : \square$、公理および規則 $(\square, \square)$ による。 $\Theta \vdash A : K$ は、$\forall$ に対してルール $(\square, *)$、$\to$ に対してルール $(*, *)$、$\lambda X{:}K$ に対してルール $(\square, \square)$ を使用して、$|\Theta| \vdash |A| : |K|$ を与えます。 $\Theta; \Gamma \vdash t : A$ は $|\Theta|, |\Gamma| \vdash |t| : |A|$ になります。マップは置換 $|A[X := B]| = |A|[X := |B|]$ で交換されるため、型の β ステップは β ステップにマップされます。このように、β等型に型を変更する$F\omega$のルールが変換ルールにマッピングされ、適用ルールにより$t\,B$が$|t|\,|B| : |A|[X := |B|] = |A[X := B]|$となる場合が該当する。
:::

::: solution exr:dept-coquand1988
1. $t$ を閉じて、$\vdash t : \bot$ で通常の状態にします。閉じているため、変数または中立項ではありません。それらの型はソートであり、$\bot$ はソート以外の通常の形式であるため、これはソートでも積でもありません。つまり、$t = \lambda C{:}D.\,u$。生成と Π 単射は、どちらも正常であるため、$D \equiv *$、$C : * \vdash u : C$、および $D = *$ を与えます。現在は$u$が正常です。 $C$は製品との互換性がないため、λではありません。 $C$ は並べ替えではないので、これは並べ替えでも積でもありません。したがって、$u$ はヘッド $C$ に対して中立であり、唯一の変数です。 $C : *$ は製品ではないため、$u = C$、そして $C : * \vdash C : C$ には $* \equiv C$ が必要ですが、これは失敗します。任意の $t$ の $\vdash t : \bot$ の場合、$t$ は @thm:dept-coc-sn による正規形式を持ち、通常形式は @thm:dept-subject-reduction によるタイプ $\bot$ になります。したがって、タイプ $\bot$ を持つ閉じた用語はなく、$\lambda C$ は一貫しています。
2. パート 1 と同様、タイプ $\Pi X{:}*.\,X \to X$ の閉じた通常の $t$ は、$X : * \vdash u : X \to X$ を備えた $\lambda X{:}*.\,u$ です。ニュートラル $u$ は、タイプ $*$ のヘッド $X$ を持ちますが、これは $X \to X$ と変換できません。つまり、$u = \lambda x{:}X.\,v$と$X : *, x : X \vdash v : X$。 $v$ という用語は、λ、並べ替え、または積ではないため、頭の $X$ または $x$ とは中立です。どちらのタイプも製品ではないため、$v$ は $X$ または $x$ となり、$x$ のみタイプ $X$ になります。唯一のクローズされた通常期間は $\lambda X{:}*.\,\lambda x{:}X.\,x$ です。
:::

::: solution exr:dept-barendregt1992
種類では、すべての種類 $K$ に対して $|K| = *$ となるため、変数 $P : K$ は型変数 $P : *$ になります。マップはタイプ内の用語を削除するため、タイプ $B$、用語 $t$ の $|B[x := t]| = |B|$ に対する帰納法によって。用語的には、$t$ の帰納法による $|t[x := u]| = |t|[x := |u|]$。

1. 型の β ステップは、マップによって削除されるファミリーの引数内の用語のリデックス、またはファミリーのリデックス $(\lambda x{:}A.B)\,t \to B[x := t]$ を短縮します。 2 番目のケースでは、最初の事実によって両側が $|B|$ にマップされます。 Π 型の一部の内部のステップは、帰納法によって $|A| \to |B|$ の一部を変更しません。したがって、β ステップでは画像は変更されず、ステップによって生成される $\equiv$ も変更されません。
2. 型 $A$ が $|\Gamma| \vdash |A| : *$ を与えるという主張と併せて、導出に関する帰納法によって。 $\Gamma, x : A \vdash b : B$ の抽象化ルールの場合、帰納仮説により $\lambda x{:}|A|.\,|b| : |A| \to |B|$ が得られます。 $f : \Pi x{:}A.B$ および $a : A$ を含むアプリケーション ルールの場合、$|f|\,|a| : |B|$ および $|B[x := a]| = |B|$ が与えられます。開始ルールと弱化により、用語変数は消去されたタイプで保持されます。変換ルールについては、パート 1 で $|A| = |B|$ が示されています。
3. ステップ $(\lambda x{:}A.\,t)\,u \to t[x := u]$ は $(\lambda x{:}|A|.\,|t|)\,|u| \to |t|[x := |u|] = |t[x := u]|$ にマップされます。コンテキスト $\mathrm{Nat} : *, \mathrm{Vec} : \mathrm{Nat} \to *, \mathrm{zero} : \mathrm{Nat}$ では、ステップ $\lambda v{:}(\lambda n{:}\mathrm{Nat}.\,\mathrm{Vec}\,n)\,\mathrm{zero}.\,v \to \lambda v{:}\mathrm{Vec}\,\mathrm{zero}.\,v$ はステップにマップされず、両側が $\lambda v{:}\mathrm{Vec}.\,v$ にマップされます。
:::

::: solution exr:dept-lean-sigma
```lean
def p : (n : Nat) × Fin (n + 1) := ⟨3, 2⟩
example : p.fst = 3 := rfl
example : p.snd = 2 := rfl
```

用語 `p.snd` は、ルール $\Sigma\mathrm{E}_2$ により、タイプ `Fin (p.fst + 1)` を持ちます。したがって、2 番目のステートメントはその型の等価であり、数値 `2` は `Fin (p.fst + 1)` の項として精緻化されます。どちらの証明も `rfl` であるため、カーネルは変換によってそれぞれを決定します。 `p` をδルールで展開し、ペアの射影を縮小します。次に、`p.fst` は `3` になり、`2` の型は `Fin (3 + 1)` になり、`Fin 4` に計算されます。
:::
