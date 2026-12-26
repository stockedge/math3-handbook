---
title: 演習
---

::: exercise exr:tstr-two-sets {level=1}
$X = \{0, 1\}$ にしましょう。 $[\![o \to o]\!]$ と $[\![o \times o]\!]$ のメンバーをリストし、$[\![(o \to o) \times o]\!]$ と $[\![o \to o + o]\!]$ (@sec:tstr-set-model) のメンバーを数えます。
:::

::: exercise exr:tstr-stuck-double {level=1}
`double (choice Nat (Nonempty.intro Nat 1))` 上で @alg:tstr-canonical を手動で実行します。どのラウンドが停止し、`Nat.succ` は何回カウントされ、どの定数がブロックしますか?
:::

::: exercise exr:tstr-stronger {level=1}
それぞれのペアについて、どちらの理論がより強いか、またはそれらが等矛盾しているかを言います。使用する結果に名前を付けます。ペアはペアノ算術と $\mathsf{PA}_2$ です。 ZFC および $\mathsf{ZFC}_1$。 ZFCとLean。 $\mathsf{ZFC}_1$と$\mathrm{CIC}_3$。
:::

::: exercise exr:tstr-count-functionals {level=2}
$X = \{0, 1\}$ について、$[\![(o \to o) \to o]\!]$ と $[\![(o \to o) \to o \to o]\!]$ のメンバーを数えます。 2 番目のセットの 256 個のメンバーのうち、第 2 章の $N$ 型の閉じた項の値はいくつありますか? `tstr -card`でカウントを確認してください。
:::

::: exercise exr:tstr-canonicity-bool {level=2}
公理なしで @thm:cic-sn の計算で `Bool` の正準性を証明します。各閉じた項 $t : \mathrm{Bool}$ は、定義上、$\mathrm{Bool.true}$ および $\mathrm{Bool.false}$ の 1 つと正確に等しいです。
:::

::: exercise exr:tstr-propext-model {level=2}
`propext` のタイプ `∀ a b : Prop, (a ↔ b) → a = b` が、設定モデルの値 $\{\emptyset\}$ を持つことを示します。次に、`∀ a : Prop, a = True ∨ a = False` にもモデルにメンバーが含まれていることを示します。
:::

::: exercise exr:tstr-uip-model {level=2}
第 11 章のように、証明の無関係性を持たない `Type` の恒等型を持つ Martin-Löf 型理論を考えてみましょう。その集合モデルでは、$\mathrm{Id}_A(a, b)$ を、$a = b$ の場合は $\{\emptyset\}$ として、そうでない場合は $\emptyset$ として読み取ります。 UIP がこのモデルにメンバーを持っていることを示し、UIP の否定には証拠がないと結論付けます。 @thm:idty-hofmann-streicher では、これは UIP について何を示していますか?
:::

::: exercise exr:tstr-separate-k3 {level=2}
@prop:tstr-finite-model で、$X = \{0, 1, 2\}$ を超えて、$\overline{m}, \overline{n}$ と $m < n \le 10$ のどの数字のペアが同じ値を持ちますか? $\overline{2}$ および $\overline{8}$ については、長さ 3 のサイクルと関数 $x \mapsto \min(x + 1, 2)$ のルールを確認してください。
:::

::: exercise exr:tstr-existence {level=2}
`Exists` と `Eq` による @thm:cic-sn の計算において、$p$ を $\exists n : \mathrm{Nat},\ \mathrm{Nat.add}\,n\,n = \underline{6}$ の閉証明とします。プログラムが証人を見つける方法と、それが何であるかを説明します。 `Classical.choice` を使用する証明でこれが失敗するのはなぜですか?
:::

::: exercise exr:tstr-sound-compute {level=2 compute=true}
`tstr.Terms` の第 2 章のすべての型付き項に対して有限集合モデルを $k = 1, 2, 3$ で実行し、各項とその正規形が等しい値を取得することを確認します。次に、$k = 2$ で同じ値を取得する異なる正規形を持つ 2 つの項を見つけ、@prop:tstr-finite-model がそれを予測することを確認します。
:::

::: exercise exr:tstr-lean-zfset {level=2 lean=true}
Lean with Mathlib で、`#check ZFSet` および `#check @Cardinal.IsInaccessible.univ` を実行します。出力内の宇宙レベルを読み取ります。`ZFSet.{u}` はどの宇宙に存在し、定理はどの基数にアクセスできないと判断しますか? `Cardinal.univ.{0, 1}` がアクセス不可能であり、`Cardinal.{0}` の基数であることを Mathlib で証明し、それを @fig:tstr-universes の $\kappa_0$ に関連付けます。
:::

::: lean exr:tstr-lean-zfset
:::

::: exercise exr:tstr-system-t {level=3}
@exr:stlc-tait1967 のゲーデルのシステム T において、$\mathbb{N}$ 型の各閉じ正規項が数値 $S(\cdots(S\,0))$ であることを証明します。システム T の正規化により、システム T の正規性を推定します。次に、ペアノ算術が、$\mathbb{N}$ 型の閉じた項ごとに、それが数値に還元されることを証明しますが、すべての閉じた項 (@thm:indt-system-t-pa) については一度に証明できない理由を説明します。
:::

::: exercise exr:tstr-set-model-sums {level=3}
@thm:tstr-set-model を積と和に拡張します。 $\langle M, N \rangle$、$\mathrm{fst}\,M$、$\mathrm{snd}\,M$、$\mathrm{inl}\,M$、$\mathrm{inr}\,M$、$\mathrm{case}$ の値を定義し、各 β ルールがその値を保持することを証明します。
:::

::: exercise exr:tstr-em-model {level=3}
@prop:tstr-axioms-sound を使用せずに、`∀ p : Prop, p ∨ ¬p` がセット モデルにメンバーを持っていることを直接示します。これがディアコネスクの定理 (@thm:lkern-diaconescu) およびモデルの公理と一致する理由を説明してください。
:::

::: exercise exr:tstr-quot-stuck {level=3}
すべてのペアに成り立つ関係を `r : Bool → Bool → Prop` とし、`h := Quot.sound (r := r) trivial : Quot.mk r true = Quot.mk r false` とします。 `@Eq.rec _ (Quot.mk r true) (fun _ _ => Nat) 5 _ h` は、@prop:tstr-choice-breaks-canonicity のように、定義上数値と等しくない `Nat` 型の閉じた項であることを示します。
:::

::: exercise exr:tstr-infinite-faithful {level=3}
無限集合 $X$ 上のモデルでは、異なる数値 $\overline{m} \ne \overline{n}$ が異なる値を持つことを示します。次に、@prop:tstr-finite-model を使用して、タイプ $N$ の 2 つの閉じた項が、βη に等しい場合に限り、すべての有限 $X$ にわたって同じ値を持つことを示します。
:::

::: exercise exr:tstr-werner1997 {level=4 source=werner1997}
Werner は、1 つのコンストラクター `sup : Π(A : Type). (A → Set) → Set` を使用してセットを帰納型 `Set` の項としてエンコードします。 `Set` の等価性とメンバーシップを @sec:tstr-weak と同様に定義し、等価性が同値関係であることを証明し、拡張性の公理、このエンコーディングの空集合とペアリングを証明します。
:::

::: exercise exr:tstr-aczel1978 {level=4 source=aczel1978}
Aczel の解釈では、$\mathrm{en}\,0 = \emptyset$ と $\mathrm{en}\,(n + 1) = \mathrm{en}\,n \cup \{\mathrm{en}\,n\}$ とし、$\omega = \mathrm{sup}\,\mathrm{Nat}\,\mathrm{en}$ とします。 $\omega$ が無限の公理、つまり $x \in \omega$ ごとに $\emptyset \in \omega$ および $x \cup \{x\} \in \omega$ を満たすことを証明します。 `Nat` が $U$ 宇宙にあるという証明はどこで使用されますか?
:::
