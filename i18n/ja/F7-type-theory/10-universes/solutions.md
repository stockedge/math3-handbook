---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:univ-why
1. $* \to *$ は、ルール $(\square, \square)$ により、タイプ $\square$ を持ちます。 $\Pi A{:}*.\,A$ は、ルール $(\square, *)$ により、タイプ $*$ を持ちます。 $\square$ には構文計算に型がないため、$\square \to *$ には型がありません。
2. `Type : Type 1`、つまり `Type → Type` は `Sort (imax 2 2)` に存在し、つまり `Type 1` になります。
:::

::: answer chk:univ-hierarchy
1. `Bool : Type`、つまり `ULift.{3} Bool : Type (max 0 3)`、つまり `Type 3` です。
2. `Type` の型: `PLift : Sort u → Type u`、`u = 0` の場合、結果は `Type 0` になります。Leanプリントは`PLift (1 = 1) : Type`。
:::

::: answer chk:univ-levels
1. $v$ のすべての値の $v + 1 \ge 1$ 以降、$\mathrm{imax}\,3\,0 = 0$、$\mathrm{imax}\,0\,3 = 3$、および $\mathrm{imax}\,u\,(v + 1) \equiv \max\,u\,(v + 1)$。
2. どちらも保持します。各値の $\max\,u\,u = u$。 $\mathrm{imax}\,u\,u$ の場合、$u = 0$ の場合は 0、$u \ge 1$ の場合は $\max\,u\,u = u$ になります。 `univ -leq` は、それぞれの場合において両方向を確認します。
:::

::: answer chk:univ-prop
1. `Prop`で。 `Nonempty α : Prop`なので、Π型は`Sort (imax 5 0)`、つまり`Type 3 : Type 4`ではなく`Prop`に住んでいます。Leanプリントは`∀ (α : Type 3), Nonempty α : Prop`。
2. `def PExists {α : Sort u} (p : α → Prop) : Prop := ∀ c : Prop, (∀ x, p x → c) → c`。
:::

::: answer chk:univ-girard-paradox
1. $* : *$ とルール $(*, *)$ により $\Pi q{:}*.\,q : *$ が得られます。このタイプの用語 $t$ は、適用ルールにより、$A : *$ ごとに $t\,A : A$ を与えます。
2. ルール $(\triangle, \square)$。タイプ $U = \Pi X{:}\square.\,\dots$ はあらゆる種類を定量化するため、これが必要です。
:::

::: answer chk:univ-irrelevance
1. いいえ。コンストラクター `Nonempty.intro (val : α)` には引数 `val` があり、これはデータでありインデックスではないため、`Nonempty.rec` は `Prop` への動機を持ちます。Leanの項は、`Nonempty α` の証明から `α` の項を読み取ることはなく、`Classical.choice` は公理でなければなりません。
2. これらは定義上等しいです。`⟨4, h₄⟩` と `⟨5, h₅⟩` は 1 つの命題の 2 つの証明であるため、`f ⟨4, h₄⟩ ≡ f ⟨5, h₅⟩` と `rfl` は方程式を証明します。
:::

::: answer chk:univ-sizes
1. 1つ。タイプは命題であり、証明 `fun _ h => h` があるため、そのセットは $\{\emptyset\}$ です。
2. `Type 0` は `ℕ` を保持し、その集合 $\omega$ は無限大です。 $V_\omega$ の各メンバーは有限であるため、$\omega \notin V_\omega$ になります。
:::

## ソリューション

::: solution exr:univ-nat-prop
`ℕ : Sort 1` と `Prop : Sort 1` であるため、`ℕ → Prop` は `Sort (imax 1 1) = Sort 1` に存在し、つまり `Type` になります。次に、`ℕ → ℕ → Prop` は `ℕ → (ℕ → Prop)` で、両方の部分が `Sort 1` に含まれるため、`Type` にも含まれます。Leanプリントは`ℕ → Prop : Type`。コドメイン `Prop` は型であり命題ではないため、`ℕ` の述語は命題ではなくデータです。
:::

::: solution exr:univ-poly-id
コンテキスト `α : Type` では、タイプ `α → α` は `Sort (imax 1 1) = Sort 1` に存在します。ドメイン `Type` は `Sort 2` に存在するため、`∀ α : Type, α → α` は `Sort (imax 2 1) = Sort 2` (つまり `Type 1`) に存在します。 `α : Sort u` では、タイプ `α → α` は `Sort (imax u u)` に存在し、ドメイン `Sort u` は `Sort (u + 1)` に存在します。したがって、型全体が $\mathrm{imax}\,(u + 1)\,(\mathrm{imax}\,u\,u)$ に存在します。 @prop:univ-imax-prop、$\mathrm{imax}\,u\,u \equiv u$ なので、レベルは $\mathrm{imax}\,(u + 1)\,u$ となり、Leanは `Sort (imax (u + 1) u)` を印刷します。 $u = 0$ および $u + 1$ の場合は 0、それ以外の場合は 0 です。
:::

::: solution exr:univ-imax-1-0
2 番目の引数が 0 であるため、$\mathrm{imax}\,1\,0 = 0$。タイプ `∀ n : ℕ, n = n` は、そのドメインが `Sort 1` にあり、そのコドメインが `Prop` にあるため、`Prop` に存在します。 $\mathrm{imax}\,0\,1 = \max\,0\,1 = 1$。 `1 = 1 → ℕ` 型 (`1 = 1` の証明から数値までの機能) は `Type` に存在し、Leanは `1 = 1 → ℕ : Type` を出力します。 Lean は、`rfl` によって `Sort (imax 1 0) = Prop` と `Sort (imax 0 1) = Type` も証明します。
:::

::: solution exr:univ-constraint-fails
1. それは失敗します。 $u \ge 1$の場合、右辺は$u + 1 \ge 2$ですが、$u = 0$の場合は1になります。`univ`は、`u≥1: 2 ≤ u+1 yes`と`u=0: 2 ≤ 1 no`を出力します。
2. それは成り立つ。 2 番目の引数 $v + 1$ はすべての値に対して少なくとも 1 であるため、右辺はいずれの場合も $\max\,u\,(v + 1)$ となり、`univ` は `true` に応答します。
3. それは失敗します。 $u \ge 1$、$v = 0$、$w \ge 1$の場合、左側が$\mathrm{imax}\,u\,w = \max\,u\,w$、右側が$\mathrm{imax}\,0\,w = w$となります。 `univ` は `u≥1 v=0 w≥1: max(u, w) ≤ w no` を出力します。 $u = 2$、$v = 0$、$w = 1$ では、値は 2 と 1 です。
:::

::: solution exr:univ-ulift
`Bool : Type`、つまり `ULift.{2} Bool : Type (max 0 2)`、つまり `Type 2` です。 `Type 1 : Type 2`、つまり `ULift.{0} (Type 1) : Type (max 2 0)`、つまり `Type 2` です。 `2 + 2 = 4 : Prop`、つまり`PLift (2 + 2 = 4) : Type`。 Lean はこれら 3 つの世界をプリントします。マップは`toU b := ULift.up b`と`ofU x := x.down`です。次に、@prop:univ-ulift のように、射影の ι 規則に従って `ofU (toU b) ≡ b` になり、構造の η 規則に従って `toU (ofU x) ≡ x` になります。 Lean は `rfl` で両方を受け入れます。
:::

::: solution exr:univ-or-large
@thm:univ-no-large-or の証明は、`True ∨ True` の異なるコンストラクター `Or.inl trivial` と `Or.inr trivial` によって構築された 1 つの命題の 2 つの証明を使用します。無関連性によりそれらは等しくなり、ι ルールによりそれらは異なる値に送信されます。コンストラクターによって構築された `Ev 4` の証明には、そのような選択肢はありません。コンストラクター `zero` は `Ev 0` のみを与えるため、`Ev 4` の証明は `add_two 2 h` になります。次に、`h : Ev 2` は `add_two 0 h'`、`h' : Ev 0` は `zero` になります。したがって、`Ev 4` には、コンストラクターによって構築された 1 つの証明 (`add_two 2 (add_two 0 zero)`) があり、引数は適用されません。 @def:univ-subsingleton-elim はコンストラクターをカウントし、`Ev` には 2 つあるため、Leanは依然として `Ev.rec` にモチーフ `(a : ℕ) → Ev a → Prop` を与えます。
:::

::: solution exr:univ-subsingleton-test
1. プロップのみ。引数 `p` の型は `Prop` ですが、これは型であり命題ではないため、`p` はデータであり、`Box` にはインデックスがありません。大規模な消去法を使用すると、`Box` の証明により命題が返されます。
2. あらゆる種類。引数 `h : a` が証明です。
3. あらゆる種類。引数 `x` は、結果 `Pt α x` のインデックスです。
4. プロップのみ。引数 `y` はデータであり、結果の唯一のインデックスは `x` です。

Leanは、`Box.rec` および `Sq.rec` モチーフを `Prop` に、`Wrap.rec` および `Pt.rec` モチーフを `Sort u_1` に与えます。 `LargeElim` も同じ答えを返します。
:::

::: solution exr:univ-pand
`def POr (a b : Prop) : Prop := ∀ c : Prop, (a → c) → (b → c) → c`。 @prop:univ-prop-impredicativeさんからのご提案です。 `h : POr a b` から、`h (a ∨ b) Or.inl Or.inr` という用語は `a ∨ b` を証明します。逆に、`h : a ∨ b` から、`fun c f g => h.elim f g` という用語は `POr a b` を証明します。Leanは両方を受け入れます。 `POr a b` が `Bool` を計算するという証明はありません。量化子の範囲は `c : Prop` を超えており、`Bool` は命題ではありません。また、`POr a b` は命題であるため、そこから `Bool` までの各関数は @prop:univ-exists-truncated によって定数となり、その証明は各命題に適用されます。
:::

::: solution exr:univ-compute-levels
`Arr` の場合、本体 `α → β` は `Sort (imax (w + 1) (z + 1))` 内にあり、宣言された型は `Sort (max w z + 1)`、つまり $\max\,(w + 1)\,(z + 1)$ です。 `univ -leq "imax (w+1) (z+1)" -than "max (w+1) (z+1)"` は 4 つのケースすべてで成功し、他の方向も同様です。 `Fam` の場合、本体 `Type w → Type w` は `Sort (imax (w + 2) (w + 2))` 内に存在し、宣言された型は `Sort (w + 2)` です。両方向とも成功します。 `Pred` の場合、本体 `α → Prop` は `Sort (imax w 1)` 内に存在し、宣言された型 `Type` は `Sort 1` です。方向 $1 \le \mathrm{imax}\,w\,1$ は保持されますが、`univ -leq "imax w 1" -than "1"` は `w≥1: w ≤ 1 no` を出力し、$w = 2$ での値は 2 です。Leanは `Arr` と `Fam` を受け入れ、`Pred` を拒否し、`α → Prop` のタイプは `Sort (max 1 w)` (`Type` が予期される) であるというメッセージを示します。結果 `Sort (max 1 w)` の宣言は受け入れられます。
:::

::: solution exr:univ-compute-hurkens
この期間の開始時点でのノード数は 2553 です。 1000 ステップごとのサイズは 19175、26083、31383、36695、40151、43847、47311、50503、52583、58331、57883、61883、66203、67035、68507、 71415、73371、76763、75715、および 79239、実行は `no normal form within 20000 steps` で終了します。サイズはレポートごとに増加しません。サイズは 58331 から 57883、76763 から 75715 に減少します。 λC では、プログラムは `Π(X : *). (((X → *) → *) → X) → (X → *) → *` が `*` に適合しないことをレポートします。これは、λC の一種である $U$ であり、$\sigma = \lambda s{:}U.\,s\,U\,\tau$ では、項 $s$ は最初の引数として `*` の型を取るため、$U$ を取ることはできません。
:::

::: solution exr:univ-lean-prop
Leanは、両側が同じ用語であるため、`rfl` による例を受け入れます。ここで、`Eq` は `Prop : Type` 型の 2 つの辺を取るため、方程式は `Prop` の項である 2 つの命題の間にあります。タイプ `∀ α : Type, α → α` は、`Type` および `Type : Type 1` を数値化するため、`Sort (imax 2 1)`、つまり `Type 1` に存在します。Leanプリントは`(α : Type) → α → α : Type 1`。それが `Type` にある場合、`Type` は `Type` 全体を定量化する型を保持しますが、@def:univ-imax のルールでは、`Prop` 以外のすべてのユニバースに対してこれを禁止しています。
:::

::: solution exr:univ-lean-lift
`ULift.{1} α : Type (max 0 1)` 以降、`example (α : Type) : Type 1 := ULift.{1} α` が受け入れられます。 2 つの証明は `fun _ h₁ h₂ => proof_irrel h₁ h₂` と `fun _ _ _ => rfl` です。 2 つ目は、@prop:univ-irrelevance のように、定義上の無関係性の証明を使用します。Leanは 3 つすべてを受け入れます。
:::

::: solution exr:univ-imax-prop-proof
証明は本文の通りです。 $b = 0$の場合は$\mathrm{imax}\,a\,b = 0 \le \max\,a\,b$。 $b \ge 1$の場合は$\mathrm{imax}\,a\,b = \max\,a\,b \ge 1$。したがって、$b = 0$ のときは $\mathrm{imax}\,a\,b = 0$ となり、両方の部分が当てはまります。結合性については、$a = 2$、$b = 0$、および $c = 1$ を使用します。次に、$\mathrm{imax}\,2\,(\mathrm{imax}\,0\,1) = \mathrm{imax}\,2\,1 = 2$ですが、$\mathrm{imax}\,(\mathrm{imax}\,2\,0)\,1 = \mathrm{imax}\,0\,1 = 1$です。最後の恒等式の場合、$b = c = 0$ の場合、両側は 0 です。$b \ge 1$ および $c \ge 1$ の場合、両側は $\max\,a\,b\,c$ です。 $b \ge 1$と$c = 0$の場合、左側が$\max\,a\,b$、右側が$\max\,(\max\,a\,b)\,0 = \max\,a\,b$となります。 $b = 0$、$c \ge 1$の場合も同様です。
:::

::: solution exr:univ-level-decidable-proof
ケース $Z$ とケースの評価 $\rho$ を修正し、$u \in Z$ の場合は $\rho(u) = 0$、それ以外の場合は $\rho(u) \ge 1$ を使用します。 $l$ の帰納法により、ステップ 2 のフォーム $F(l)$ が値 $[\![l]\!]_\rho$ を持つことを示します。 $0$ の場合、形式は $0$ です。 $Z$ の変数の場合、その値は $0$ です。 $Z$ の外側の変数 $u$ の場合、それは $u + 0$ です。 $l + 1$の場合、各部と定数に1を加算すると最大値に1が加算されます。 $\max\,l\,m$ の場合、両方の形式の部分、つまり各変数のより大きなオフセットと、2 つの値の最大値を与えるより大きな定数が保持されます。 $\mathrm{imax}\,l\,m$ の場合: $F(m)$ が $0$ の場合、$[\![m]\!]_\rho = 0$ となり、値は 0 になります。それ以外の場合、$F(m)$ には定数 $c \ge 1$ または $\rho(u) \ge 1$ を含む部分 $u + k$ が含まれるため、$[\![m]\!]_\rho \ge 1$ となり、値は 2 つの値の $\max$ になります。 $\rho(u) + k \ge k + 1 \ge c$ 以降、部品 $u + k$ に $k + 1 \ge c$ がある場合、$c$ をドロップすると値が保持されます。

ケースでステップ 3 が成功した場合、$F(l)$ の各部分は、ケースの各 $\rho$ で最大でも $F(m)$ の一部になります: $u + k \le u + k'$、および $c \le d$ または $c \le k' + 1 \le \rho(v) + k'$。つまり$[\![l]\!]_\rho \le [\![m]\!]_\rho$。部品 $u + k$ が原因でステップ 3 が失敗した場合は、$K$ で定数と $F(m)$ のオフセットを制限します。 $\rho(u) = N$ に $N > K + 1$、$Z$ の外側の他の変数を 1、$Z$ の変数を 0 に設定します。次に、$[\![l]\!]_\rho \ge N + k$ ですが、$F(m)$ の各部分は最大でも $K + 1 < N$ または $N + k'$ と $k' < k$ です。 $c$ が原因でステップ 3 が失敗した場合は、$Z$ の外側のすべての変数を 1 に設定します。次に、$[\![l]\!]_\rho \ge c$ になりますが、$F(m)$ の値は $\max\,(d, k'_1 + 1, \dots) < c$ になります。したがって、$l \le m$ は、$2^n$ の各ケースでステップ 3 が成功したときに正確に成立し、$l \equiv m$ はそのような 2 つのチェックです。
:::

::: solution exr:univ-subsingleton-proof
その証拠は@thm:univ-subsingletonです。 $c : \Pi \vec{x}.\,T\,\vec{p}\,\vec{\imath}(\vec{x})$ と書き、$c\,\vec{a}$ と $c\,\vec{b}$ を 1 つの型にします。 $k$、$j < k$ の $a_j \equiv b_j$ の帰納法により、$k$ 番目の引数は同じ型になります。それが命題であれば、無関係で$a_k \equiv b_k$。それ以外の場合、$k$ 番目の引数は結果のインデックス $\imath_j$ であり、2 つの型 $T\,\vec{p}\,\vec{\imath}(\vec{a})$ と $T\,\vec{p}\,\vec{\imath}(\vec{b})$ は等しいため、$a_k \equiv b_k$ になります。 ι-reduct は同じ部品から構築されているため、同等です。トランスポートの場合、`h ▸ x` は、動機 `fun b _ => C b`、値 `x`、証明 `h` を備えた `Eq.rec` です。 `h : a = a` と `Eq.refl a : a = a` なので、無関係な場合は `h ≡ Eq.refl a` になります。 `Eq` の ι ルールにより、`Eq.rec x (Eq.refl a)` は `x` に短縮されます。 2 つのルールは、定義的証明の無関連性と ι ルールです。Leanは `(h ▸ x : C a) = x := rfl` を受け入れます。
:::

::: solution exr:univ-hurkens-steps
$\sigma$と$\tau$を展開します。次に、$\sigma\,(\tau\,t) \to \tau\,t\,U\,\tau$、および $\tau$ の 3 つの引数 $t$、$U$、および $\tau$ がそれぞれ 1 つの β ステップに入り、$\lambda p{:}\mathcal{P}U.\,t\,(\lambda x{:}U.\,p\,(\tau\,(x\,U\,\tau)))$ が得られます。項 $x\,U\,\tau$ は $\sigma\,x$ の縮約であるため、@eq:univ-sigma-tau は β まで保持されます。

$\ell_1$、$p : \mathcal{P}U$、$h_1 : \Pi x{:}U.\,\sigma\,x\,p \to p\,x$。続いて$h_1\,\Omega : \sigma\,\Omega\,p \to p\,\Omega$。 $t_0 = \lambda p{:}\mathcal{P}U.\,\Pi x{:}U.\,(\sigma\,x\,p \to p\,x)$ には、$\Omega = \tau\,t_0$、$\sigma\,\Omega\,p =_\beta t_0\,p' =_\beta \Pi x{:}U.\,\sigma\,x\,p' \to p'\,x$ があります。次に、$\sigma\,x\,p' \to p'\,x$ の β に等しい $h_1\,(\tau\,(\sigma\,x)) : \sigma\,(\tau\,(\sigma\,x))\,p \to p\,(\tau\,(\sigma\,x))$ です。したがって、$\lambda x{:}U.\,h_1\,(\tau\,(\sigma\,x))$ の型は変換により $\sigma\,\Omega\,p$ となり、$\ell_1\,p\,h_1 : p\,\Omega$ になります。

ルール $(\triangle, \square)$ タイプは $U$: $X : \square$ と $\square : \triangle$ で、本体 $(\mathcal{P}\mathcal{P}X \to X) \to \mathcal{P}\mathcal{P}X$ はルール $(\square, \square)$ による種類です。タイプ $\mathcal{P}\mathcal{P}U \to U$ は、種類から種類まで Π タイプであるため、ルール $(\square, \square)$ によりタイプされます。
:::

::: solution exr:univ-girard1972
この論文は、Burali-Forti (@thm:wo-burali-forti) のパラドックスに従っています。これは、システム U 内で、サイズ順に並べられた十分に根拠のあるすべての注文のタイプを形成し、この注文自体が十分に根拠があることを示しており、そのため、この注文はそのタイプの注文であり、それ自体よりも小さいです。ルール $(\triangle, *)$ は、あらゆる種類にわたって定量化する命題を形成します。ハルケンという用語にはそのような命題はありません。ドメイン $\square$ を持つ唯一の量化子は $U = \Pi X{:}\square.\,\dots$ にあり、その本体は種類であるため、ルール $(\triangle, \square)$ が使用されます。その命題は、$(\square, *)$ および $(*, *)$ のルールに従って、$U$ の点とクラスを定量化します。したがって、λU⁻で十分です。
:::

::: solution exr:univ-hurkens1995
セットの表記では、$\mathcal{P}\mathcal{P}U$ 内の各 $t$ に対する方程式は $\sigma(\tau(t)) = \{p \mid \{y \mid \tau(\sigma(y)) \in p\} \in t\}$ です。$\tau(\sigma(y)) \in p$ を持つ点のクラス $y$ が $t$ にあるとき、クラス $p$ は $\sigma(\tau(t))$ にあります。 @eq:univ-hurkens-defs の用語では、メンバーシップはアプリケーションであり、クラス $\{y \mid \tau(\sigma(y)) \in p\}$ は $p' = \lambda y{:}U.\,p\,(\tau\,(\sigma\,y))$ です。したがって、方程式では $\sigma\,(\tau\,t)\,p =_\beta t\,p'$ となりますが、これは @exr:univ-hurkens-steps でチェックされた @eq:univ-sigma-tau です。十分に根拠があることが証明され、反駁されている点は、$\Omega$ です。
:::
